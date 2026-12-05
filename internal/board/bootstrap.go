package board

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// BootstrapOptions identifies the durable principals for an embedded host.
// AdministratorToken is the token previously returned by Bootstrap, if any.
type BootstrapOptions struct {
	AdministratorID    string
	AdministratorToken string
	HumanID            string
	HumanName          string
}

// BootstrapResult contains the IDs and credential the host can use over REST.
type BootstrapResult struct {
	AdministratorID    string
	AdministratorToken string
	HumanID            string
}

func (BootstrapOptions) String() string   { return "[board bootstrap options]" }
func (BootstrapOptions) GoString() string { return "[board bootstrap options]" }
func (BootstrapResult) String() string    { return "[board bootstrap result]" }
func (BootstrapResult) GoString() string  { return "[board bootstrap result]" }

func (s *Service) Bootstrap(ctx context.Context, input BootstrapOptions) (BootstrapResult, error) {
	admin := Principal{ID: input.AdministratorID, Role: Administrator}
	human := Principal{ID: input.HumanID, Role: Human, Grants: GrantRead | GrantRespond}
	if !validPrincipal(admin) || !validPrincipal(human) || admin.ID == human.ID || !validText(input.HumanName, 256, true) {
		return BootstrapResult{}, ErrInvalid
	}
	return transact(ctx, s.db, func(tx *sql.Tx) (BootstrapResult, error) {
		if err := registerPrincipal(ctx, tx, admin); err != nil {
			return BootstrapResult{}, err
		}
		if err := registerPrincipal(ctx, tx, human); err != nil {
			return BootstrapResult{}, err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE principals SET display_name=? WHERE id=? AND display_name<>?", input.HumanName, human.ID, input.HumanName); err != nil {
			return BootstrapResult{}, err
		}
		secret := input.AdministratorToken
		if secret == "" {
			token, err := issueToken(ctx, tx, admin.ID, time.Time{}, 0)
			if err != nil {
				return BootstrapResult{}, err
			}
			secret = token.Secret
		} else {
			digest := sha256.Sum256([]byte(secret))
			var valid bool
			err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM tokens
				WHERE principal_id=? AND digest=? AND board_id IS NULL AND revoked=0 AND expires_at=0)`,
				admin.ID, digest[:]).Scan(&valid)
			if err != nil {
				return BootstrapResult{}, err
			}
			if !valid {
				return BootstrapResult{}, ErrUnauthenticated
			}
		}
		return BootstrapResult{AdministratorID: admin.ID, AdministratorToken: secret, HumanID: human.ID}, nil
	})
}

// DisplayName returns a principal's display name, or ErrNotFound.
func (s *Service) DisplayName(ctx context.Context, principalID string) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, "SELECT display_name FROM principals WHERE id=?", principalID).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

// ValidDisplayName reports whether name can be a human display name.
func ValidDisplayName(name string) bool { return validText(name, 256, true) }

// SetDisplayName updates a principal's display name. A principal that is not
// registered yet is left unchanged.
func (s *Service) SetDisplayName(ctx context.Context, principalID, name string) error {
	if !ValidDisplayName(name) {
		return fmt.Errorf("%w: display name must be 1 to 256 bytes", ErrInvalid)
	}
	_, err := s.db.ExecContext(ctx, "UPDATE principals SET display_name=? WHERE id=?", name, principalID)
	return err
}
