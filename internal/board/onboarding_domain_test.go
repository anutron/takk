package board_test

import (
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/board"
)

func TestSetupDomainPostsOnlyMissingTodos(t *testing.T) {
	for _, commands := range []board.SetupDomainCommands{{}, {Resolver: "sudo puma-dev -setup -d test:board"}} {
		name := "already configured"
		if commands.Resolver != "" {
			name = "resolver missing"
		}
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			s, _, _, _ := fixture(t, board.ProjectMode)
			human := board.Bearer(must(s.CreateToken(ctx, board.Principal{ID: "reviewer", Role: board.Human, Grants: board.GrantRead | board.GrantRespond}, time.Time{}, 0)).Secret)
			b := must(s.PrepareOnboarding(ctx, human))
			preferences := board.SetupPreferences{Mode: board.ProjectMode, LocalURL: "http://takk.localhost:7337", DomainURL: "https://takk.board"}
			for _, choice := range []string{"yes", "domain"} {
				item := must(s.List(ctx, human, b.ID, board.ListFilter{Kind: "decision"})).Items[0]
				answer := must(s.Resolve(ctx, human, b.ID, board.Response{ActionID: choice, ItemID: item.ID, ExpectedRevision: item.Revision, Action: "answer", Choice: choice}))
				if answer.Outcome != "resolved" {
					t.Fatalf("answer: %+v", answer)
				}
				pending := must(s.AdvanceOnboarding(ctx, preferences, func(p board.SetupPreferences) error {
					preferences = p
					return nil
				}))
				if pending != (choice == "domain") {
					t.Fatalf("pending after %s: %t", choice, pending)
				}
			}
			configured := 0
			configure := func() error { configured++; return nil }
			check := func() (board.SetupDomainCommands, error) { return commands, nil }
			reconcile := func() bool { return must(s.ReconcileSetupDomain(ctx, configure, check)) }
			if ready := reconcile(); ready != (commands.Resolver == "") {
				t.Fatalf("initial readiness = %t", ready)
			}
			reconcile()
			todos := must(s.List(ctx, human, b.ID, board.ListFilter{Kind: "todo", IncludeClosed: true})).Items
			if commands.Resolver == "" {
				if len(todos) != 0 {
					t.Fatalf("unexpected todos: %+v", todos)
				}
			} else {
				if len(todos) != 1 || todos[0].Subject != "Let puma-dev answer for .board" || todos[0].Terminal {
					t.Fatalf("resolver todo: %+v", todos)
				}
				commands.Resolver = ""
				if !reconcile() || !must(s.GetItem(ctx, human, todos[0].ID)).Terminal {
					t.Fatal("resolver todo did not resolve after its check passed")
				}
			}
			saves := 0
			for range 2 {
				if err := s.ConfirmSetupDomain(ctx, preferences.DomainURL, func() error { saves++; return nil }); err != nil {
					t.Fatal(err)
				}
			}
			updates := must(s.List(ctx, human, b.ID, board.ListFilter{Kind: "fyi"})).Items
			if configured != 1 || saves != 1 || len(updates) != 1 || updates[0].Subject != "Your board now lives at https://takk.board" {
				t.Fatalf("configuration count %d, activation count %d, FYIs %+v", configured, saves, updates)
			}
		})
	}
}
