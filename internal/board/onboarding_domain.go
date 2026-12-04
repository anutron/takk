package board

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// SetupDomainCommands contains the remaining manual steps. An empty command
// means the corresponding local check already passes.
type SetupDomainCommands struct {
	Install  string
	Resolver string
	Launch   string
}

// ApplySetupSettings shares the setup board and custom-kind behavior with the
// onboarding cards. Save runs after the database changes have been staged.
func (s *Service) ApplySetupSettings(ctx context.Context, domain *bool, kinds []string, save func() error) error {
	_, err := transact(ctx, s.db, func(tx *sql.Tx) (bool, error) {
		if kinds != nil {
			if err := s.addSetupKinds(ctx, tx, kinds); err != nil {
				return false, err
			}
		}
		if domain != nil {
			b, err := s.setupBoard(ctx, tx)
			if errors.Is(err, sql.ErrNoRows) {
				return false, ErrNotFound
			}
			if err != nil {
				return false, err
			}
			if err := s.setSetupDomain(ctx, tx, b.ID, *domain); err != nil {
				return false, err
			}
		}
		return true, save()
	})
	return err
}

func (s *Service) setSetupDomain(ctx context.Context, tx *sql.Tx, boardID int64, enabled bool) error {
	if enabled {
		_, err := tx.ExecContext(ctx, `UPDATE onboarding SET domain_todos=COALESCE(domain_todos,'null') WHERE board_id=?`, boardID)
		return err
	}
	var stored sql.NullString
	var legacy sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT domain_todos,domain_item_id FROM onboarding WHERE board_id=?`, boardID).Scan(&stored, &legacy); err != nil {
		return err
	}
	var todos map[string]int64
	if stored.Valid {
		if err := json.Unmarshal([]byte(stored.String), &todos); err != nil {
			return err
		}
	}
	if legacy.Valid {
		if todos == nil {
			todos = make(map[string]int64)
		}
		todos["legacy"] = legacy.Int64
	}
	for _, id := range todos {
		if err := s.resolveSetupItem(ctx, tx, boardID, id, "The board is set to open on localhost."); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE onboarding SET domain_todos=NULL,domain_item_id=NULL WHERE board_id=?`, boardID)
	return err
}

// ReconcileSetupDomain creates the missing todos once and closes them as their
// checks pass. Its result indicates when the caller can probe HTTPS.
func (s *Service) ReconcileSetupDomain(ctx context.Context, configure func() error, check func() (SetupDomainCommands, error)) (bool, error) {
	return transact(ctx, s.db, func(tx *sql.Tx) (bool, error) {
		b, err := s.setupBoard(ctx, tx)
		if err != nil {
			return false, err
		}
		var stored sql.NullString
		var legacyAction sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT domain_todos,domain_item_id FROM onboarding WHERE board_id=?`, b.ID).Scan(&stored, &legacyAction); err != nil {
			return false, err
		}
		if !stored.Valid && !legacyAction.Valid {
			return false, nil
		}
		var todos map[string]int64
		if stored.Valid {
			if err := json.Unmarshal([]byte(stored.String), &todos); err != nil {
				return false, err
			}
		}
		if todos == nil {
			if err := configure(); err != nil {
				return false, err
			}
		}
		commands, err := check()
		if err != nil {
			return false, err
		}
		steps := []struct{ key, subject, body, command string }{
			{"install", "Install puma-dev", "Run this in Terminal to install puma-dev with Homebrew.", commands.Install},
			{"resolver", "Let puma-dev answer for .board", "Run this in Terminal to add the local resolver.", commands.Resolver},
			{"launch", "Restart puma-dev with .board added", "Run this in Terminal to serve .board alongside your existing endings.", commands.Launch},
		}
		initial := todos == nil
		if initial {
			todos = make(map[string]int64)
		}
		previousCount := len(todos)
		for _, step := range steps {
			if initial && step.command != "" {
				command, _ := json.Marshal(step.command)
				item, err := s.postOnBoard(ctx, tx, setupActor, b, PostInput{
					Kind: "todo", Subject: step.subject, Body: step.body,
					Fields: map[string]json.RawMessage{"command": command},
				})
				if err != nil {
					return false, err
				}
				todos[step.key] = item.ID
			}
			if id := todos[step.key]; id != 0 && step.command == "" {
				if err := s.resolveSetupItem(ctx, tx, b.ID, id, "The local check passed."); err != nil {
					return false, err
				}
				delete(todos, step.key)
			}
		}
		if legacyAction.Valid {
			if err := s.resolveSetupItem(ctx, tx, b.ID, legacyAction.Int64, "Replaced by individual setup todos for any remaining steps."); err != nil {
				return false, err
			}
		}
		if initial || len(todos) != previousCount {
			if err := saveDomainTodos(ctx, tx, b.ID, todos); err != nil {
				return false, err
			}
		}
		return commands == (SetupDomainCommands{}), nil
	})
}

func saveDomainTodos(ctx context.Context, tx *sql.Tx, boardID int64, todos map[string]int64) error {
	raw, _ := json.Marshal(todos)
	_, err := tx.ExecContext(ctx, `UPDATE onboarding SET domain_todos=?,domain_item_id=NULL WHERE board_id=?`, string(raw), boardID)
	return err
}

func (s *Service) ConfirmSetupDomain(ctx context.Context, origin string, save func() error) error {
	_, err := transact(ctx, s.db, func(tx *sql.Tx) (bool, error) {
		b, err := s.setupBoard(ctx, tx)
		if err != nil {
			return false, err
		}
		var ready bool
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(domain_todos='{}',0) FROM onboarding WHERE board_id=?`, b.ID).Scan(&ready); err != nil || !ready {
			return false, err
		}
		if _, err := s.postOnBoard(ctx, tx, setupActor, b, PostInput{
			Kind: "fyi", Subject: "Your board now lives at " + origin,
		}); err != nil {
			return false, err
		}
		if err := save(); err != nil {
			return false, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE onboarding SET domain_todos=NULL WHERE board_id=?`, b.ID)
		return true, err
	})
	return err
}
