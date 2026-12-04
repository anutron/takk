package board_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/store"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func fixture(t *testing.T, mode board.OwnershipMode) (*board.Service, string, board.Credential, board.Credential) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "board.sqlite")
	ctx := context.Background()
	db := must(store.Open(ctx, path))
	t.Cleanup(func() { db.Close() })
	s := must(board.New(db, board.Settings{Mode: mode, Namespace: "test", Name: "default", AllowOverride: true}))
	agent := must(s.CreateToken(ctx, board.Principal{ID: "agent", Role: board.Agent, Project: "project", Session: "session", Grants: board.GrantRead | board.GrantPost | board.GrantUpdate | board.GrantRespond | board.GrantCreateBoard | board.GrantInbox}, time.Time{}, 0))
	admin := must(s.CreateToken(ctx, board.Principal{ID: "admin", Role: board.Administrator}, time.Time{}, 0))
	return s, path, board.Bearer(agent.Secret), board.Bearer(admin.Secret)
}

func TestDefaultBoard(t *testing.T) {
	for _, tc := range []struct {
		mode board.OwnershipMode
		same bool
	}{{board.ProjectMode, true}, {board.SessionMode, false}, {board.NamedMode, true}} {
		t.Run(string(tc.mode), func(t *testing.T) {
			ctx := context.Background()
			s, _, agent, admin := fixture(t, tc.mode)
			other := board.Bearer(must(s.CreateToken(ctx, board.Principal{ID: "second", Role: board.Agent, Project: "project", Session: "other", Grants: board.GrantRead}, time.Time{}, 0)).Secret)
			b := must(s.ResolveBoard(ctx, agent, 0))
			second := must(s.ResolveBoard(ctx, other, 0))
			if (b.ID == second.ID) != tc.same {
				t.Fatalf("boards %d and %d", b.ID, second.ID)
			}
			manual := must(s.CreateBoard(ctx, agent, "manual", true))
			if got := must(s.ResolveBoard(ctx, agent, 0)); got.ID != manual.ID {
				t.Fatalf("default = %+v", got)
			}
			if got := must(s.ResolveBoard(ctx, other, 0)); got.ID != second.ID {
				t.Fatalf("other default = %+v", got)
			}
			if _, err := s.GetBoard(ctx, other, manual.ID); !errors.Is(err, board.ErrForbidden) {
				t.Fatalf("cross-board: %v", err)
			}
			if _, err := s.GetBoard(ctx, admin, manual.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRevisionAndAttention(t *testing.T) {
	ctx := context.Background()
	s, path, agent, admin := fixture(t, board.ProjectMode)
	i := must(s.Post(ctx, agent, 0, board.PostInput{Kind: "decision", Subject: "Choose", Body: "Original"}))
	must(s.SetRead(ctx, admin, i.ID, i.Revision, true))
	secondDB := must(store.Open(ctx, path))
	defer secondDB.Close()
	second := must(board.New(secondDB, board.Settings{Mode: board.ProjectMode, Namespace: "test", AllowOverride: true}))
	body := "New text"
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, writer := range []*board.Service{s, second} {
		wg.Go(func() {
			_, err := writer.Update(ctx, agent, i.ID, i.Revision, board.UpdateInput{Body: &body})
			results <- err
		})
	}
	wg.Wait()
	close(results)
	var success, conflicts int
	for err := range results {
		switch {
		case err == nil:
			success++
		case errors.Is(err, board.ErrConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if success != 1 || conflicts != 1 {
		t.Fatalf("success=%d conflicts=%d", success, conflicts)
	}
	if _, err := s.SetRead(ctx, admin, i.ID, i.Revision, true); !errors.Is(err, board.ErrConflict) {
		t.Fatalf("stale read: %v", err)
	}
	current := must(s.GetItem(ctx, admin, i.ID))
	if current.Read || current.Body != body {
		t.Fatalf("item = %+v", current)
	}
}

func TestKinds(t *testing.T) {
	ctx := context.Background()
	s, _, agent, admin := fixture(t, board.NamedMode)
	b := must(s.ResolveBoard(ctx, agent, 0))
	def := board.Kind{Key: "example/pick", Label: "Pick", Purpose: "Collect a selection", Initial: "open", States: []board.State{{Key: "open"}, {Key: "done", Terminal: true}}, Fields: []board.Field{{Key: "choice", Type: board.FieldEnum, Required: true, Values: []string{"a", "b"}}}, Transitions: []board.Transition{{Key: "answer", From: "open", To: "done", Roles: []board.Role{board.Human}, Feedback: board.FeedbackAnswer}}}
	if _, err := s.PublishKind(ctx, agent, def); !errors.Is(err, board.ErrForbidden) {
		t.Fatalf("publish: %v", err)
	}
	for _, key := range []string{"example/pick", "example/second", "example/third"} {
		def.Key = key
		must(s.PublishKind(ctx, admin, def))
	}
	must(s.SetBoardKinds(ctx, admin, b.ID, []string{"decision", "fyi", "action", "todo", "example/pick", "example/second", "example/third"}))
	if got := must(s.Kinds(ctx, agent, b.ID)); len(got) != 7 {
		t.Fatalf("catalog: %d", len(got))
	}
	for _, tc := range []struct {
		value string
		valid bool
	}{{"\"a\"", true}, {"\"z\"", false}, {"null", false}, {"true", false}} {
		_, err := s.Post(ctx, agent, b.ID, board.PostInput{Kind: "example/pick", Subject: "Pick one", Fields: map[string]json.RawMessage{"choice": json.RawMessage(tc.value)}})
		if tc.valid && err != nil || !tc.valid && !errors.Is(err, board.ErrInvalid) {
			t.Fatalf("%s: %v", tc.value, err)
		}
	}
	first := must(s.List(ctx, agent, b.ID, board.ListFilter{Kind: "example/pick"})).Items[0]
	def.Key = "example/pick"
	def.Fields[0].Values = []string{"new"}
	must(s.PublishKind(ctx, admin, def))
	if pinned := must(s.ItemKind(ctx, agent, first.ID)); pinned.Version != 1 || pinned.Fields[0].Values[0] != "a" {
		t.Fatalf("pinned = %+v", pinned)
	}
}

func TestRecoveryAndReplay(t *testing.T) {
	ctx := context.Background()
	s, path, agent, admin := fixture(t, board.ProjectMode)
	i := must(s.Post(ctx, agent, 0, board.PostInput{Kind: "decision", Subject: "Choose", Body: "Original"}))
	fyi := must(s.Post(ctx, agent, i.BoardID, board.PostInput{Kind: "fyi", Subject: "FYI"}))
	cursor := must(s.List(ctx, agent, i.BoardID, board.ListFilter{})).Cursor
	comment := board.Response{ActionID: "comment", Action: "comment", ItemID: i.ID, ExpectedRevision: i.Revision, Note: "Feedback"}
	secondComment := comment
	secondComment.ActionID = "comment-two"
	secondComment.Note = "Follow-up"
	dismiss := board.Response{ActionID: "dismiss", Action: "dismiss", ItemID: fyi.ID, ExpectedRevision: fyi.Revision}
	batch := must(s.Respond(ctx, admin, i.BoardID, []board.Response{comment, secondComment, dismiss}))
	if batch[0].Receipt == nil || batch[0].Receipt.Item.Revision != i.Revision ||
		batch[1].Receipt == nil || batch[2].Receipt == nil || !batch[2].Receipt.Item.Terminal {
		t.Fatalf("batch: %+v", batch)
	}
	stale := board.Response{ActionID: "stale", Action: "answer", ItemID: i.ID, ExpectedRevision: i.Revision + 1, Choice: "text"}
	answer := board.Response{ActionID: "answer", Action: "answer", ItemID: i.ID, ExpectedRevision: i.Revision, Choice: "text"}
	results := must(s.Respond(ctx, admin, i.BoardID, []board.Response{stale, answer}))
	if results[0].Outcome != "conflict" || results[1].Receipt == nil {
		t.Fatalf("partial: %+v", results)
	}
	db := must(store.Open(ctx, path))
	defer db.Close()
	s = must(board.New(db, board.Settings{Mode: board.ProjectMode, Namespace: "test", AllowOverride: true}))
	replay := must(s.Respond(ctx, admin, i.BoardID, []board.Response{comment}))
	if replay[0].Receipt == nil || replay[0].Receipt.Item.Revision != i.Revision {
		t.Fatalf("receipt replay: %+v", replay)
	}
	page := must(s.Events(ctx, agent, i.BoardID, cursor, 1))
	if len(page.Events) != 1 || !page.More {
		t.Fatalf("page: %+v", page)
	}
	if again := must(s.Events(ctx, agent, i.BoardID, cursor, 1)); again.Events[0].ID != page.Events[0].ID {
		t.Fatal("replay changed event ID")
	}
	notices := must(s.Inbox(ctx, agent, i.BoardID, 20))
	if len(notices) != 2 || len(notices[0].Feedback) != 2 || notices[0].Feedback[0].ActionID != "comment" ||
		notices[0].Feedback[1].ActionID != "comment-two" {
		t.Fatalf("notices: %+v", notices)
	}
	claimID := []int64{notices[1].ID}
	var claims sync.WaitGroup
	claimed := make(chan int, 2)
	for _, claim := range []string{"first", "second"} {
		claims.Go(func() { claimed <- must(s.SetWakeClaim(ctx, agent, i.BoardID, claimID, claim, false)) })
	}
	claims.Wait()
	if total := <-claimed + <-claimed; total != 1 {
		t.Fatalf("wake claim won %d times, want exactly one", total)
	}
	reopened := must(store.Open(ctx, path))
	defer reopened.Close()
	s = must(board.New(reopened, board.Settings{Mode: board.ProjectMode, Namespace: "test", AllowOverride: true}))
	if n := must(s.SetWakeClaim(ctx, agent, i.BoardID, claimID, "other", true)); n != 0 {
		t.Fatal("a different attempt released the claim")
	}
	if _, err := s.Acknowledge(ctx, agent, i.BoardID, []int64{notices[0].ID}); err != nil {
		t.Fatal(err)
	}
	snapshot := must(s.List(ctx, agent, i.BoardID, board.ListFilter{}))
	if err := s.PruneEvents(ctx, snapshot.Cursor); err != nil {
		t.Fatal(err)
	}
	if page := must(s.Events(ctx, agent, i.BoardID, cursor, 20)); !page.Resnapshot {
		t.Fatalf("expected retention gap: %+v", page)
	}
	if rest := must(s.Inbox(ctx, agent, i.BoardID, 20)); len(rest) != 1 || rest[0].ID != notices[1].ID || !rest[0].WakeClaimed {
		t.Fatalf("inbox: %+v", rest)
	}
	if n := must(s.SetWakeClaim(ctx, agent, i.BoardID, claimID, "later", false)); n != 0 {
		t.Fatal("a repeated wake claim succeeded after reopening the database")
	}
}
