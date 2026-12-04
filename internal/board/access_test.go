package board_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/store"
)

func TestCredentialScopeAndRevocation(t *testing.T) {
	ctx := context.Background()
	s, path, agent, admin := fixture(t, board.ProjectMode)
	b := must(s.ResolveBoard(ctx, agent, 0))
	second := must(s.CreateBoard(ctx, agent, "second", false))
	human := must(s.CreateToken(ctx, board.Principal{ID: "reviewer", Role: board.Human, Grants: board.GrantRead | board.GrantRespond}, time.Time{}, 0))
	for _, id := range []int64{b.ID, second.ID} {
		if err := s.SetMembership(ctx, admin, id, "reviewer", true); err != nil {
			t.Fatal(err)
		}
	}
	scoped := must(s.IssueScopedToken(ctx, admin, "reviewer", b.ID, time.Now().Add(time.Hour)))
	review := board.Bearer(scoped.Secret)
	if got := must(s.ListBoards(ctx, review, 0, 20)); len(got) != 1 || got[0].ID != b.ID {
		t.Fatalf("scoped boards: %+v", got)
	}
	if _, err := s.Events(ctx, review, second.ID, "", 10); !errors.Is(err, board.ErrForbidden) {
		t.Fatalf("cross-board poll: %v", err)
	}
	db := must(store.Open(ctx, path))
	defer db.Close()
	must(db.ExecContext(ctx, "UPDATE tokens SET expires_at=? WHERE id=?", time.Now().Add(-time.Minute).UnixNano(), scoped.ID))
	if _, err := s.Events(ctx, review, b.ID, "", 10); !errors.Is(err, board.ErrUnauthenticated) {
		t.Fatalf("expired credential poll: %v", err)
	}
	must(db.ExecContext(ctx, "UPDATE tokens SET expires_at=? WHERE id=?", time.Now().Add(time.Hour).UnixNano(), scoped.ID))
	if err := s.SetMembership(ctx, admin, b.ID, "reviewer", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Events(ctx, review, b.ID, "", 10); !errors.Is(err, board.ErrForbidden) {
		t.Fatalf("poll after membership removal: %v", err)
	}
	if err := s.RevokeToken(ctx, human.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, board.Bearer(human.Secret)); !errors.Is(err, board.ErrUnauthenticated) {
		t.Fatalf("auth after revocation: %v", err)
	}
	raw := must(os.ReadFile(path))
	if strings.Contains(string(raw), human.Secret) || strings.Contains(string(raw), scoped.Secret) {
		t.Fatal("stored plaintext credential")
	}
}
