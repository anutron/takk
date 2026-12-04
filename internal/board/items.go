package board

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

func pageLimit(limit int) int {
	if limit <= 0 {
		return 50
	}
	return min(limit, 200)
}

func readItem(ctx context.Context, tx *sql.Tx, boardID, itemID int64) (Item, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT payload FROM items WHERE id=? AND board_id=?`, itemID, boardID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, err
	}
	return decodeItem(raw)
}

func decodeItem(raw string) (Item, error) {
	var i Item
	err := json.Unmarshal([]byte(raw), &i)
	return i, err
}

func (s *Service) itemFor(ctx context.Context, tx *sql.Tx, a access, itemID int64) (Item, boardRecord, error) {
	var id int64
	args := append([]any{itemID}, s.boardArgs(a)...)
	err := tx.QueryRowContext(ctx, `SELECT b.id FROM items i JOIN boards b ON b.id=i.board_id WHERE i.id=?`+boardAccess, args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, boardRecord{}, ErrNotFound
	}
	if err != nil {
		return Item{}, boardRecord{}, err
	}
	b, err := s.boardFor(ctx, tx, a, id)
	if err != nil {
		return Item{}, b, err
	}
	i, err := readItem(ctx, tx, b.ID, itemID)
	return i, b, err
}

func (s *Service) GetItem(ctx context.Context, cred Credential, itemID int64) (Item, error) {
	return authorized(ctx, s, cred, GrantRead, func(tx *sql.Tx, a access) (Item, error) {
		i, _, err := s.itemFor(ctx, tx, a, itemID)
		return i, err
	})
}

func setAttention(i *Item, k Kind) {
	i.AttentionUnread = !i.Terminal && !i.Read && i.DeferredAt == nil && !k.Quiet &&
		!((i.Kind == "action" || i.Kind == "todo") && fieldBool(i.Fields, "trigger_pending"))
}

func validItemContent(subject, body string) bool {
	return validText(subject, 240, true) && !strings.ContainsFunc(subject, unicode.IsControl) &&
		validText(body, 64*1024, false)
}

func (s *Service) Post(ctx context.Context, cred Credential, boardID int64, input PostInput) (Item, error) {
	return authorized(ctx, s, cred, GrantPost, func(tx *sql.Tx, a access) (Item, error) {
		b, err := s.resolveBoard(ctx, tx, a, boardID)
		if err != nil {
			return Item{}, err
		}
		item, err := s.postOnBoard(ctx, tx, a, b, input)
		if err != nil {
			return item, err
		}
		return item, s.completeSetupTrial(ctx, tx, b, a)
	})
}

func (s *Service) postOnBoard(ctx context.Context, tx *sql.Tx, a access, b boardRecord, input PostInput) (Item, error) {
	if !validItemContent(input.Subject, input.Body) || !validKindKey(input.Kind) {
		return Item{}, ErrInvalid
	}
	enabled, err := s.enabledKeys(b)
	if err != nil {
		return Item{}, err
	}
	found := false
	for _, key := range enabled {
		if key == input.Kind {
			found = true
			break
		}
	}
	if !found {
		return Item{}, fmt.Errorf("%w: kind is not enabled", ErrInvalid)
	}
	k, err := s.kindForBoard(ctx, tx, b.Mode, input.Kind)
	if err != nil {
		return Item{}, err
	}
	actor, err := actorFor(ctx, tx, a, input.Actor)
	if err != nil {
		return Item{}, err
	}
	assignee := input.Assignee
	if assignee == "" {
		assignee = actor
	}
	if assignee != a.ID {
		if assignee != actor && !a.has(GrantManageBoard) {
			return Item{}, ErrForbidden
		}
		p, err := readPrincipal(ctx, tx, assignee)
		if errors.Is(err, sql.ErrNoRows) {
			return Item{}, ErrForbidden
		}
		if err != nil {
			return Item{}, err
		}
		if _, err := s.boardFor(ctx, tx, access{Principal: p}, b.ID); err != nil {
			return Item{}, err
		}
	}
	fields := mergeFields(nil, input.Fields)
	if (k.Key == "action" || k.Key == "todo") && fieldString(fields, "trigger") != "" && fields["trigger_pending"] == nil {
		fields["trigger_pending"] = json.RawMessage("true")
	}
	// A null value is allowed only as an explicit removal on update.
	for key, value := range input.Fields {
		if value == nil || strings.TrimSpace(string(value)) == "null" {
			return Item{}, fmt.Errorf("%w: null field %s", ErrInvalid, key)
		}
	}
	if err := checkPatch(a, k, input.Fields); err != nil {
		return Item{}, err
	}
	if err := s.validateFields(ctx, tx, k, b.ID, fields); err != nil {
		return Item{}, err
	}
	now := time.Now().UTC()
	i := Item{BoardID: b.ID, Kind: k.Key, KindVersion: k.Version, Subject: input.Subject, Body: input.Body, Fields: fields,
		State: k.Initial, Revision: 1, CreatedAt: now, UpdatedAt: now, Author: actor, UpdatedBy: actor, Assignee: assignee, AuthorPrincipal: a.ID, UpdatedByPrincipal: a.ID}
	setAttention(&i, k)
	err = tx.QueryRowContext(ctx, `INSERT INTO items(id,board_id,kind,kind_version,revision,payload)
		SELECT value+1,?,?,?,?, '{}' FROM board_sequences WHERE name='item' AND value<9223372036854775807
		RETURNING id`, b.ID, k.Key, k.Version, i.Revision).Scan(&i.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, fmt.Errorf("%w: item IDs exhausted", ErrConflict)
	}
	if err != nil {
		return Item{}, err
	}
	if err := s.saveItem(ctx, tx, i, i.Revision, "posted", now); err != nil {
		return Item{}, err
	}
	return i, nil
}

func mergeFields(existing, patch map[string]json.RawMessage) map[string]json.RawMessage {
	fields := make(map[string]json.RawMessage, len(existing)+len(patch))
	for key, value := range existing {
		fields[key] = value
	}
	for key, value := range patch {
		if strings.TrimSpace(string(value)) == "null" {
			delete(fields, key)
			continue
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, value); err == nil {
			fields[key] = compact.Bytes()
		} else {
			fields[key] = value
		}
	}
	return fields
}

func checkPatch(a access, k Kind, patch map[string]json.RawMessage) error {
	for key := range patch {
		known := false
		for _, f := range k.Fields {
			if f.Key == key {
				if f.IntegrationOnly && !a.isIntegration() {
					return fmt.Errorf("%w: field %s requires an integration writer", ErrForbidden, key)
				}
				known = true
				break
			}
		}
		if !known {
			return fmt.Errorf("%w: unknown field %s", ErrInvalid, key)
		}
	}
	return nil
}

func sameFields(left, right map[string]json.RawMessage, ignore string) bool {
	equal := func(a, b map[string]json.RawMessage) bool {
		for k, v := range a {
			if k != ignore && !bytes.Equal(v, b[k]) {
				return false
			}
		}
		return true
	}
	return equal(left, right) && equal(right, left)
}

func checkRevision(i Item, expected int64) error {
	if expected <= 0 {
		return ErrInvalid
	}
	if expected != i.Revision {
		return ErrConflict
	}
	return nil
}

func setRevision(i *Item, now time.Time, a access, actor string) {
	i.Revision++
	i.UpdatedAt = now
	i.UpdatedBy = actor
	i.UpdatedByPrincipal = a.ID
}

func canEdit(a access, i Item, actor string) bool {
	return a.Role != Human && (a.has(GrantManageBoard) || a.ID == i.AuthorPrincipal || actor == i.Author)
}

func (s *Service) Update(ctx context.Context, cred Credential, id, expected int64, input UpdateInput) (Item, error) {
	return authorized(ctx, s, cred, GrantUpdate, func(tx *sql.Tx, a access) (Item, error) {
		i, _, err := s.itemFor(ctx, tx, a, id)
		if err != nil {
			return Item{}, err
		}
		actor, err := actorFor(ctx, tx, a, input.Actor)
		if err != nil {
			return Item{}, err
		}
		if !canEdit(a, i, actor) {
			return Item{}, ErrForbidden
		}
		if err := checkRevision(i, expected); err != nil {
			return Item{}, err
		}
		if i.Terminal {
			return Item{}, ErrClosed
		}
		k, err := s.loadKind(ctx, tx, i.Kind, i.KindVersion)
		if err != nil {
			return Item{}, err
		}
		if err := checkPatch(a, k, input.Fields); err != nil {
			return Item{}, err
		}
		fields := mergeFields(i.Fields, input.Fields)
		subject, body := i.Subject, i.Body
		if input.Subject != nil {
			subject = *input.Subject
		}
		if input.Body != nil {
			body = *input.Body
		}
		if !validItemContent(subject, body) {
			return Item{}, ErrInvalid
		}
		if err := s.validateFields(ctx, tx, k, i.BoardID, fields); err != nil {
			return Item{}, err
		}
		if subject == i.Subject && body == i.Body && sameFields(fields, i.Fields, "") {
			return i, nil
		}
		ignore := ""
		if i.Kind == "action" || i.Kind == "todo" {
			ignore = "trigger_pending"
		}
		material := subject != i.Subject || body != i.Body || !sameFields(fields, i.Fields, ignore)
		i.Subject, i.Body, i.Fields = subject, body, fields
		now := time.Now().UTC()
		if material {
			setRevision(&i, now, a, actor)
		} else {
			i.UpdatedBy, i.UpdatedByPrincipal = actor, a.ID
		}
		if k.UnreadOnEdit {
			i.Read = false
		}
		setAttention(&i, k)
		return i, s.saveItem(ctx, tx, i, expected, "updated", now)
	})
}

// MigrateItem explicitly applies a newer version of the same definition.
func (s *Service) MigrateItem(ctx context.Context, cred Credential, id, expected int64, version int, patch map[string]json.RawMessage) (Item, error) {
	return authorized(ctx, s, cred, GrantManageBoard|GrantUpdate, func(tx *sql.Tx, a access) (Item, error) {
		i, _, err := s.itemFor(ctx, tx, a, id)
		if err != nil {
			return Item{}, err
		}
		if err := checkRevision(i, expected); err != nil {
			return Item{}, err
		}
		if i.Terminal {
			return Item{}, ErrClosed
		}
		if version <= i.KindVersion {
			return Item{}, ErrInvalid
		}
		k, err := s.loadKind(ctx, tx, i.Kind, version)
		if err != nil {
			return Item{}, err
		}
		state, ok := k.state(i.State)
		if !ok || state.Terminal != i.Terminal {
			return Item{}, ErrInvalid
		}
		if err := checkPatch(a, k, patch); err != nil {
			return Item{}, err
		}
		fields := mergeFields(i.Fields, patch)
		if err := s.validateFields(ctx, tx, k, i.BoardID, fields); err != nil {
			return Item{}, err
		}
		now := time.Now().UTC()
		i.KindVersion, i.Fields = version, fields
		setRevision(&i, now, a, a.ID)
		if k.UnreadOnEdit {
			i.Read = false
		}
		setAttention(&i, k)
		return i, s.saveItem(ctx, tx, i, expected, "migrated", now)
	})
}

func (s *Service) SetRead(ctx context.Context, cred Credential, id, expected int64, read bool) (Item, error) {
	return s.changeAttention(ctx, cred, id, expected, "read", func(i *Item, _ time.Time) bool {
		if i.Read == read {
			return false
		}
		i.Read = read
		return true
	})
}

func (s *Service) Defer(ctx context.Context, cred Credential, id, expected int64, deferred bool) (Item, error) {
	op := "restored"
	if deferred {
		op = "deferred"
	}
	return s.changeAttention(ctx, cred, id, expected, op, func(i *Item, now time.Time) bool {
		if (i.DeferredAt != nil) == deferred {
			return false
		}
		i.DeferredAt = nil
		if deferred {
			i.DeferredAt = &now
		}
		return true
	})
}

func (s *Service) changeAttention(ctx context.Context, cred Credential, id, expected int64, op string, apply func(*Item, time.Time) bool) (Item, error) {
	return authorized(ctx, s, cred, GrantRespond, func(tx *sql.Tx, a access) (Item, error) {
		if a.Role != Human && a.Role != Administrator {
			return Item{}, ErrForbidden
		}
		i, _, err := s.itemFor(ctx, tx, a, id)
		if err != nil {
			return Item{}, err
		}
		if err := checkRevision(i, expected); err != nil {
			return Item{}, err
		}
		if i.Terminal {
			return Item{}, ErrClosed
		}
		now := time.Now().UTC()
		if !apply(&i, now) {
			return i, nil
		}
		k, err := s.loadKind(ctx, tx, i.Kind, i.KindVersion)
		if err != nil {
			return Item{}, err
		}
		setAttention(&i, k)
		return i, s.saveItem(ctx, tx, i, expected, op, now)
	})
}

func (s *Service) saveItem(ctx context.Context, tx *sql.Tx, i Item, expected int64, op string, now time.Time) error {
	raw, err := json.Marshal(i)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE items SET kind_version=?,revision=?,payload=? WHERE id=? AND board_id=? AND revision=?`, i.KindVersion, i.Revision, string(raw), i.ID, i.BoardID, expected)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrConflict
	}
	return s.emit(ctx, tx, i, op, now)
}

func (s *Service) List(ctx context.Context, cred Credential, boardID int64, filter ListFilter) (Snapshot, error) {
	return authorized(ctx, s, cred, GrantRead, func(tx *sql.Tx, a access) (Snapshot, error) {
		var b boardRecord
		var err error
		if boardID == 0 {
			b, err = s.resolveBoard(ctx, tx, a, 0)
		} else {
			b, err = s.boardFor(ctx, tx, a, boardID)
		}
		if err != nil {
			return Snapshot{}, err
		}
		counts, err := countItems(ctx, tx, b.ID)
		if err != nil {
			return Snapshot{}, err
		}
		out := Snapshot{Items: []Item{}, Counts: counts, Cursor: makeCursor(b.ID, b.head)}
		limit := pageLimit(filter.Limit)
		rows, err := tx.QueryContext(ctx, `SELECT payload FROM items WHERE board_id=? AND id>?
			AND (?='' OR kind=?) AND (?='' OR state=?) AND (? OR terminal=0)
			AND (? OR deferred=0 OR terminal=1) ORDER BY id LIMIT ?`, b.ID, filter.AfterID, filter.Kind, filter.Kind,
			filter.State, filter.State, filter.IncludeClosed, filter.IncludeDeferred, limit+1)
		if err != nil {
			return Snapshot{}, err
		}
		defer rows.Close()
		for rows.Next() {
			if len(out.Items) == limit {
				out.NextID = out.Items[limit-1].ID
				break
			}
			var raw string
			if err := rows.Scan(&raw); err != nil {
				return Snapshot{}, err
			}
			i, err := decodeItem(raw)
			if err != nil {
				return Snapshot{}, err
			}
			out.Items = append(out.Items, i)
		}
		if err := rows.Close(); err != nil {
			return Snapshot{}, err
		}
		if err := rows.Err(); err != nil {
			return Snapshot{}, err
		}
		if filter.IncludeDefinitions {
			type kindVersion struct {
				key     string
				version int
			}
			seen := make(map[kindVersion]bool)
			for _, item := range out.Items {
				key := kindVersion{item.Kind, item.KindVersion}
				if seen[key] {
					continue
				}
				kind, err := s.loadKind(ctx, tx, key.key, key.version)
				if err != nil {
					return Snapshot{}, err
				}
				out.Definitions = append(out.Definitions, kind)
				seen[key] = true
			}
		}
		return out, nil
	})
}

func countItems(ctx context.Context, tx *sql.Tx, boardID int64) (Counts, error) {
	counts := Counts{ByKind: map[string]ItemCounts{}}
	rows, err := tx.QueryContext(ctx, `SELECT kind,
		COUNT(*) FILTER (WHERE terminal=0 AND deferred=0), COUNT(*) FILTER (WHERE terminal=0 AND deferred=1),
		COUNT(*) FILTER (WHERE terminal=1), COUNT(*) FILTER (WHERE unread=1)
		FROM items WHERE board_id=? GROUP BY kind`, boardID)
	if err != nil {
		return counts, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var c ItemCounts
		if err := rows.Scan(&key, &c.Open, &c.Deferred, &c.Closed, &c.Unread); err != nil {
			return counts, err
		}
		counts.addKind(key, c)
	}
	return counts, rows.Err()
}
