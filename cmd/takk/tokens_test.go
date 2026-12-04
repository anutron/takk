package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/store"
)

func TestTokenLifecycle(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "board.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := board.New(db, board.Settings{})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err = tokenCommand(ctx, s, []string{"create", "--project", "project", "--session", "session", "agent"}, &out, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	secret := strings.TrimSpace(out.String())
	cred := board.Bearer(secret)
	p, err := s.Authenticate(ctx, cred)
	if err != nil || p.ID != "agent" || p.Project != "project" || p.Session != "session" {
		t.Fatalf("authenticate: %+v, %v", p, err)
	}
	out.Reset()
	if err := tokenCommand(ctx, s, []string{"list"}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), secret) {
		t.Fatal("token list exposed a credential")
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatal("expected one token in list")
	}
	id, _, _ := strings.Cut(lines[1], "\t")
	if err := tokenCommand(ctx, s, []string{"revoke", id}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, cred); !errors.Is(err, board.ErrUnauthenticated) {
		t.Fatalf("revoked token authenticated: %v", err)
	}
}
