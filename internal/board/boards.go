package board

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const manualMode OwnershipMode = "manual"

type boardRecord struct {
	Board
	key   string
	kinds sql.NullString
	head  int64
	floor int64
}

const boardColumns = "b.id,b.name,b.mode,b.owner,b.ownership_key,b.kinds,b.event_head,b.event_floor"

func scanBoard(row interface{ Scan(...any) error }) (boardRecord, error) {
	var b boardRecord
	err := row.Scan(&b.ID, &b.Name, &b.Mode, &b.Owner, &b.key, &b.kinds, &b.head, &b.floor)
	return b, err
}

// Scope checks go through the same SQL predicate for collection and direct
// reads. A denied membership can override a derived project/session membership.
const boardAccess = ` AND b.mode<>'removed-demo' AND b.namespace=? AND (?=0 OR b.id=?) AND
	(?='' OR b.id IN (SELECT value FROM json_each(NULLIF(?,'')))) AND (
	?='administrator' OR COALESCE(
		(SELECT allowed FROM members WHERE board_id=b.id AND principal_id=?),
		b.owner=? OR (? IN ('agent','integration') AND b.mode=? AND b.ownership_key=? AND ?<>'')
	)
)`

func (s *Service) boardArgs(a access) []any {
	key, _, _ := s.ownership(a)
	cfg := s.settings()
	return []any{cfg.Namespace, a.boardID, a.boardID, a.browserBoards, a.browserBoards, a.Role, a.ID, a.ID, a.Role, cfg.Mode, key, key}
}

func (s *Service) boardFor(ctx context.Context, tx *sql.Tx, a access, id int64) (boardRecord, error) {
	args := append([]any{id}, s.boardArgs(a)...)
	b, err := scanBoard(tx.QueryRowContext(ctx, `SELECT `+boardColumns+` FROM boards b WHERE b.id=?`+boardAccess, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrForbidden
	}
	return b, err
}

func (s *Service) ownership(a access) (key, name string, err error) {
	cfg := s.settings()
	switch cfg.Mode {
	case ProjectMode:
		key, name = a.Project, a.Project
	case SessionMode:
		key, name = a.Session, a.Session
	case NamedMode:
		key, name = cfg.Name, cfg.Name
	}
	if strings.TrimSpace(key) == "" {
		err = fmt.Errorf("%w: missing registered %s context", ErrInvalid, s.settings().Mode)
	}
	return
}

func (s *Service) resolveBoard(ctx context.Context, tx *sql.Tx, a access, explicit int64) (boardRecord, error) {
	if explicit != 0 {
		if !s.settings().AllowOverride && a.boardID == 0 && a.Role == Agent {
			b, err := s.resolveBoard(ctx, tx, a, 0)
			if err != nil {
				return b, err
			}
			if b.ID != explicit {
				return boardRecord{}, ErrForbidden
			}
			return b, nil
		}
		return s.boardFor(ctx, tx, a, explicit)
	}
	if a.boardID != 0 {
		return s.boardFor(ctx, tx, a, a.boardID)
	}
	if s.settings().AllowOverride && a.Session != "" {
		var selected int64
		err := tx.QueryRowContext(ctx, `SELECT board_id FROM selections WHERE namespace=? AND principal_id=? AND session=?`, s.settings().Namespace, a.ID, a.Session).Scan(&selected)
		if err == nil {
			return s.boardFor(ctx, tx, a, selected)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return boardRecord{}, err
		}
	}
	if a.Role == Human {
		return boardRecord{}, ErrForbidden
	}
	key, name, err := s.ownership(a)
	if err != nil {
		return boardRecord{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO boards(namespace, mode, ownership_key, name, owner) VALUES(?,?,?,?,?) ON CONFLICT(namespace,mode,ownership_key) DO NOTHING`, s.settings().Namespace, s.settings().Mode, key, name, a.ID); err != nil {
		return boardRecord{}, err
	}
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM boards WHERE namespace=? AND mode=? AND ownership_key=?`, s.settings().Namespace, s.settings().Mode, key).Scan(&id)
	if err != nil {
		return boardRecord{}, err
	}
	return s.boardFor(ctx, tx, a, id)
}

func (s *Service) ResolveBoard(ctx context.Context, cred Credential, explicit int64) (Board, error) {
	return authorized(ctx, s, cred, GrantRead, func(tx *sql.Tx, a access) (Board, error) {
		b, err := s.resolveBoard(ctx, tx, a, explicit)
		return b.Board, err
	})
}

func (s *Service) CreateBoard(ctx context.Context, cred Credential, name string, selectForSession bool) (Board, error) {
	return authorized(ctx, s, cred, GrantCreateBoard, func(tx *sql.Tx, a access) (Board, error) {
		if !s.settings().AllowOverride || a.boardID != 0 {
			return Board{}, ErrForbidden
		}
		name = strings.TrimSpace(name)
		if !validText(name, 128, true) || selectForSession && a.Session == "" {
			return Board{}, ErrInvalid
		}
		var id int64
		err := tx.QueryRowContext(ctx, `INSERT INTO boards(namespace,mode,ownership_key,name,owner) VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING RETURNING id`, s.settings().Namespace, manualMode, name, name, a.ID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return Board{}, ErrConflict
		}
		if err != nil {
			return Board{}, err
		}
		if selectForSession {
			if err := s.selectBoard(ctx, tx, a, id); err != nil {
				return Board{}, err
			}
		}
		return Board{ID: id, Name: name, Mode: manualMode, Owner: a.ID}, nil
	})
}

func (s *Service) selectBoard(ctx context.Context, tx *sql.Tx, a access, id int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO selections(namespace,principal_id,session,board_id) VALUES(?,?,?,?)
		ON CONFLICT(namespace,principal_id,session) DO UPDATE SET board_id=excluded.board_id`, s.settings().Namespace, a.ID, a.Session, id)
	return err
}

func (s *Service) SelectBoard(ctx context.Context, cred Credential, id int64) error {
	_, err := authorized(ctx, s, cred, GrantRead, func(tx *sql.Tx, a access) (struct{}, error) {
		if !s.settings().AllowOverride || a.boardID != 0 || a.browserBoards != "" || a.Session == "" {
			return struct{}{}, ErrForbidden
		}
		if id == 0 {
			_, err := tx.ExecContext(ctx, `DELETE FROM selections WHERE namespace=? AND principal_id=? AND session=?`, s.settings().Namespace, a.ID, a.Session)
			return struct{}{}, err
		}
		if _, err := s.boardFor(ctx, tx, a, id); err != nil {
			return struct{}{}, err
		}
		return struct{}{}, s.selectBoard(ctx, tx, a, id)
	})
	return err
}

func (s *Service) GetBoard(ctx context.Context, cred Credential, id int64) (Board, error) {
	return authorized(ctx, s, cred, GrantRead, func(tx *sql.Tx, a access) (Board, error) {
		b, err := s.boardFor(ctx, tx, a, id)
		return b.Board, err
	})
}

func (s *Service) ListBoards(ctx context.Context, cred Credential, after int64, limit int) ([]Board, error) {
	return authorized(ctx, s, cred, GrantRead, func(tx *sql.Tx, a access) ([]Board, error) {
		args := append([]any{after}, s.boardArgs(a)...)
		rows, err := tx.QueryContext(ctx, `SELECT `+boardColumns+` FROM boards b WHERE b.id>?`+boardAccess+` ORDER BY b.id LIMIT ?`, append(args, pageLimit(limit))...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		result := []Board{}
		for rows.Next() {
			b, err := scanBoard(rows)
			if err != nil {
				return nil, err
			}
			result = append(result, b.Board)
		}
		return result, rows.Err()
	})
}

func (s *Service) SetMembership(ctx context.Context, cred Credential, id int64, principal string, allowed bool) error {
	_, err := authorized(ctx, s, cred, GrantManageBoard, func(tx *sql.Tx, a access) (struct{}, error) {
		if a.boardID != 0 {
			return struct{}{}, ErrForbidden
		}
		if _, err := s.boardFor(ctx, tx, a, id); err != nil {
			return struct{}{}, err
		}
		if _, err := readPrincipal(ctx, tx, principal); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return struct{}{}, ErrNotFound
			}
			return struct{}{}, err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO members(board_id,principal_id,allowed) VALUES(?,?,?) ON CONFLICT DO UPDATE SET allowed=excluded.allowed`, id, principal, allowed)
		return struct{}{}, err
	})
	return err
}

func (s *Service) SetBoardKinds(ctx context.Context, cred Credential, id int64, keys []string) ([]Kind, error) {
	return authorized(ctx, s, cred, GrantManageBoard, func(tx *sql.Tx, a access) ([]Kind, error) {
		if a.boardID != 0 {
			return nil, ErrForbidden
		}
		b, err := s.boardFor(ctx, tx, a, id)
		if err != nil {
			return nil, err
		}
		if !validKindList(keys) {
			return nil, ErrInvalid
		}
		kinds, err := s.kindCatalog(ctx, tx, b.Mode, keys)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(keys)
		if err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE boards SET kinds=? WHERE id=?`, string(value), id); err != nil {
			return nil, err
		}
		return kinds, nil
	})
}
