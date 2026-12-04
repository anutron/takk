package board

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Each cursor covers one board. The sequence is a durable SQLite event ID,
// independent of timestamps and acknowledgment.
func makeCursor(boardID, sequence int64) string {
	var raw [16]byte
	binary.BigEndian.PutUint64(raw[:8], uint64(boardID))
	binary.BigEndian.PutUint64(raw[8:], uint64(sequence))
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

func parseCursor(cursor string) (boardID, sequence int64, err error) {
	if len(cursor) != 22 {
		return 0, 0, ErrInvalid
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil || len(raw) != 16 {
		return 0, 0, ErrInvalid
	}
	boardID = int64(binary.BigEndian.Uint64(raw[:8]))
	sequence = int64(binary.BigEndian.Uint64(raw[8:]))
	if boardID <= 0 || sequence < 0 {
		return 0, 0, ErrInvalid
	}
	return boardID, sequence, nil
}

func (s *Service) emit(ctx context.Context, tx *sql.Tx, i Item, op string, now time.Time) error {
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO events(board_id,item_id,revision,operation,at) VALUES(?,?,?,?,?) RETURNING id`,
		i.BoardID, i.ID, i.Revision, op, now.Format(time.RFC3339Nano)).Scan(&id)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE boards SET event_head=? WHERE id=?`, id, i.BoardID); err != nil {
		return err
	}
	var cutoff int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM events WHERE board_id=? ORDER BY id DESC LIMIT 1 OFFSET ?`, i.BoardID, s.settings().EventRetention).Scan(&cutoff)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return pruneEvents(ctx, tx, i.BoardID, cutoff)
}

func pruneEvents(ctx context.Context, tx *sql.Tx, boardID, through int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM events WHERE board_id=? AND id<=?`, boardID, through); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE boards SET event_floor=MAX(event_floor,?) WHERE id=?`, through, boardID)
	return err
}

// PruneEvents is a local maintenance operation. Pending inbox notices and
// receipts have separate lifetimes and remain recoverable.
func (s *Service) PruneEvents(ctx context.Context, cursor string) error {
	id, sequence, err := parseCursor(cursor)
	if err != nil {
		return err
	}
	_, err = transact(ctx, s.db, func(tx *sql.Tx) (struct{}, error) {
		var head int64
		err := tx.QueryRowContext(ctx, `SELECT event_head FROM boards WHERE namespace=? AND id=?`, s.settings().Namespace, id).Scan(&head)
		if errors.Is(err, sql.ErrNoRows) {
			return struct{}{}, ErrNotFound
		}
		if err != nil {
			return struct{}{}, err
		}
		if sequence > head {
			return struct{}{}, ErrInvalid
		}
		return struct{}{}, pruneEvents(ctx, tx, id, sequence)
	})
	return err
}

func (s *Service) Events(ctx context.Context, cred Credential, boardID int64, cursor string, limit int) (EventPage, error) {
	return authorized(ctx, s, cred, GrantRead, func(tx *sql.Tx, a access) (EventPage, error) {
		b, err := s.boardFor(ctx, tx, a, boardID)
		if err != nil {
			return EventPage{}, err
		}
		var sequence int64
		if cursor != "" {
			var id int64
			id, sequence, err = parseCursor(cursor)
			if err != nil || id != boardID || sequence > b.head {
				return EventPage{}, ErrInvalid
			}
		}
		out := EventPage{Events: []Event{}, Cursor: makeCursor(boardID, sequence)}
		if sequence < b.floor {
			out.Resnapshot = true
			return out, nil
		}
		limit = pageLimit(limit)
		rows, err := tx.QueryContext(ctx, `SELECT id,item_id,revision,operation,at FROM events WHERE board_id=? AND id>? ORDER BY id LIMIT ?`, boardID, sequence, limit+1)
		if err != nil {
			return EventPage{}, err
		}
		defer rows.Close()
		for rows.Next() {
			if len(out.Events) == limit {
				out.More = true
				break
			}
			e := Event{BoardID: boardID}
			var at string
			if err := rows.Scan(&e.ID, &e.ItemID, &e.Revision, &e.Operation, &at); err != nil {
				return EventPage{}, err
			}
			e.At, err = time.Parse(time.RFC3339Nano, at)
			if err != nil {
				return EventPage{}, err
			}
			out.Events = append(out.Events, e)
			out.Cursor = makeCursor(boardID, e.ID)
		}
		return out, rows.Err()
	})
}

// WaitEvents polls without holding a transaction while waiting. It repeats the
// authentication and board checks on each read.
func (s *Service) WaitEvents(ctx context.Context, cred Credential, boardID int64, cursor string, limit int, wait time.Duration) (EventPage, error) {
	if wait <= 0 {
		return s.Events(ctx, cred, boardID, cursor, limit)
	}
	timer := time.NewTimer(min(wait, 30*time.Second))
	defer timer.Stop()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		page, err := s.Events(ctx, cred, boardID, cursor, limit)
		if err != nil || page.Resnapshot || len(page.Events) > 0 {
			return page, err
		}
		select {
		case <-ctx.Done():
			return EventPage{}, ctx.Err()
		case <-timer.C:
			return s.Events(ctx, cred, boardID, cursor, limit)
		case <-ticker.C:
		}
	}
}

func writeNotice(ctx context.Context, tx *sql.Tx, boardID int64, feedback []acceptedFeedback, now time.Time) error {
	if len(feedback) == 0 {
		return nil
	}
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO notices(board_id) VALUES(?) RETURNING id`, boardID).Scan(&id)
	if err != nil {
		return err
	}
	recipients := map[string][]acceptedFeedback{}
	for _, f := range feedback {
		recipients[f.recipient] = append(recipients[f.recipient], f)
	}
	for recipient, entries := range recipients {
		notice := Notice{ID: id, BoardID: boardID, At: now}
		var summary strings.Builder
		for _, f := range entries {
			notice.Feedback = append(notice.Feedback, f.ref)
			status := f.ref.Result
			if status == "commented" {
				status = "commented (still open)"
			}
			fmt.Fprintf(&summary, "Item %d %s (%s): %s\n", f.ref.ItemID, status, f.ref.Action, boardUTF8Prefix(f.subject, 128))
			if f.note != "" {
				fmt.Fprintln(&summary, boardUTF8Prefix(f.note, 96))
			}
		}
		// At most 16 bounded entries; refs keep full feedback available.
		notice.Summary = summary.String()
		raw, err := json.Marshal(notice)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO notice_recipients(notice_id,recipient,payload) VALUES(?,?,?)`, id, recipient, string(raw)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Inbox(ctx context.Context, cred Credential, boardID int64, limit int) ([]Notice, error) {
	return authorized(ctx, s, cred, GrantInbox, func(tx *sql.Tx, a access) ([]Notice, error) {
		if _, err := s.boardFor(ctx, tx, a, boardID); err != nil {
			return nil, err
		}
		rows, err := tx.QueryContext(ctx, `SELECT r.payload, r.wake_claim IS NOT NULL FROM notice_recipients r JOIN notices n ON n.id=r.notice_id
			WHERE r.recipient=? AND n.board_id=? AND r.acked=0 ORDER BY n.id LIMIT ?`, a.ID, boardID, pageLimit(limit))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []Notice{}
		for rows.Next() {
			var raw string
			var claimed bool
			var notice Notice
			if err := rows.Scan(&raw, &claimed); err != nil {
				return nil, err
			}
			if err := json.Unmarshal([]byte(raw), &notice); err != nil {
				return nil, err
			}
			notice.WakeClaimed = claimed
			out = append(out, notice)
		}
		return out, rows.Err()
	})
}

// SetWakeClaim reserves a wake attempt without acknowledging pending feedback.
// Only the owner can release its claim after a known unsuccessful submission.
func (s *Service) SetWakeClaim(ctx context.Context, cred Credential, boardID int64, ids []int64, claim string, release bool) (int, error) {
	return authorized(ctx, s, cred, GrantInbox, func(tx *sql.Tx, a access) (int, error) {
		if _, err := s.boardFor(ctx, tx, a, boardID); err != nil {
			return 0, err
		}
		if len(ids) == 0 || len(ids) > 100 || !identifier.MatchString(claim) {
			return 0, ErrInvalid
		}
		statement := `UPDATE notice_recipients SET wake_claim=? WHERE wake_claim IS NULL`
		if release {
			statement = `UPDATE notice_recipients SET wake_claim=NULL WHERE wake_claim=?`
		}
		statement += ` AND notice_id=? AND recipient=? AND acked=0
			AND EXISTS(SELECT 1 FROM notices WHERE id=? AND board_id=?)`
		var changed int
		for _, id := range ids {
			if id <= 0 {
				return 0, ErrInvalid
			}
			res, err := tx.ExecContext(ctx, statement, claim, id, a.ID, id, boardID)
			if err != nil {
				return 0, err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return 0, err
			}
			changed += int(n)
		}
		return changed, nil
	})
}

func (s *Service) Acknowledge(ctx context.Context, cred Credential, boardID int64, ids []int64) (int, error) {
	return authorized(ctx, s, cred, GrantInbox, func(tx *sql.Tx, a access) (int, error) {
		if _, err := s.boardFor(ctx, tx, a, boardID); err != nil {
			return 0, err
		}
		if len(ids) == 0 || len(ids) > 200 {
			return 0, ErrInvalid
		}
		var count int
		for _, id := range ids {
			if id <= 0 {
				return 0, ErrInvalid
			}
			res, err := tx.ExecContext(ctx, `UPDATE notice_recipients SET acked=1 WHERE notice_id=? AND recipient=? AND acked=0
				AND EXISTS(SELECT 1 FROM notices WHERE id=? AND board_id=?)`, id, a.ID, id, boardID)
			if err != nil {
				return 0, err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return 0, err
			}
			count += int(n)
		}
		return count, nil
	})
}
