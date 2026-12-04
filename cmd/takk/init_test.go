package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
	"github.com/argus-foundry/takk/internal/store"
)

func newInitService(t *testing.T) (*board.Service, config.Config) {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(context.Background(), filepath.Join(dir, "board.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := board.New(db, board.Settings{AllowOverride: true})
	if err != nil {
		t.Fatal(err)
	}
	return s, config.Config{DataDir: dir}
}

func TestInitWritesPrivateProjectToken(t *testing.T) {
	ctx := context.Background()
	s, cfg := newInitService(t)
	var out bytes.Buffer
	if err := initCommand(ctx, cfg, s, "/work/My Project!", []string{}, &out, &out); err != nil {
		t.Fatal(err)
	}
	path := tokenFilePath(cfg, "My-Project")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("token file mode %v", info.Mode().Perm())
	}
	raw, _ := os.ReadFile(path)
	secret := strings.TrimSpace(string(raw))
	if strings.Contains(out.String(), secret) {
		t.Fatal("init printed the secret")
	}
	cred := board.Bearer(secret)
	p, err := s.Authenticate(ctx, cred)
	if err != nil || p.Role != board.Agent || p.Project != "My-Project" {
		t.Fatalf("principal %+v, %v", p, err)
	}
	if _, err := s.ResolveBoard(ctx, cred, 0); err != nil {
		t.Fatalf("project board did not resolve: %v", err)
	}
	// Re-running replaces the credential and keeps the registration.
	if err := initCommand(ctx, cfg, s, "/elsewhere", []string{"-project", "My-Project"}, &out, &out); err != nil {
		t.Fatal(err)
	}
	next, _ := os.ReadFile(path)
	if strings.TrimSpace(string(next)) == secret {
		t.Fatal("expected a replacement credential")
	}
	if _, err := s.Authenticate(ctx, board.Bearer(strings.TrimSpace(string(next)))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, cred); !errors.Is(err, board.ErrUnauthenticated) {
		t.Fatalf("superseded credential still active: %v", err)
	}
}

func TestInitIsolatesSessionsOnTheSameBoard(t *testing.T) {
	ctx := context.Background()
	s, cfg := newInitService(t)
	initSession := func(name string, flags ...string) board.Credential {
		t.Helper()
		if err := initCommand(ctx, cfg, s, "/work/demo", flags, io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(cfg.DataDir, "tokens", name+".token"))
		if err != nil {
			t.Fatal(err)
		}
		return board.Bearer(strings.TrimSpace(string(raw)))
	}
	a := initSession("demo")
	b := initSession("demo.second", "-session", "second")
	item, err := s.Post(ctx, a, 0, board.PostInput{Kind: "decision", Subject: "Choose"})
	if err != nil {
		t.Fatal(err)
	}
	shared, err := s.ResolveBoard(ctx, b, 0)
	if err != nil || shared.ID != item.BoardID {
		t.Fatalf("shared project board: %+v (%v)", shared, err)
	}
	issued, err := s.CreateToken(ctx, board.Principal{ID: "admin", Role: board.Administrator}, time.Time{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.Resolve(ctx, board.Bearer(issued.Secret), shared.ID, board.Response{
		ActionID: "answer", ItemID: item.ID, ExpectedRevision: item.Revision, Action: "answer", Choice: "Yes",
	})
	if err != nil || result.Outcome != "resolved" {
		t.Fatalf("answer: %+v (%v)", result, err)
	}
	notices, err := s.Inbox(ctx, a, shared.ID, 10)
	if err != nil || len(notices) != 1 {
		t.Fatalf("posting session inbox: %+v (%v)", notices, err)
	}
	id := notices[0].ID
	if notices, err := s.Inbox(ctx, b, shared.ID, 10); err != nil || len(notices) != 0 {
		t.Fatalf("other session inbox: %+v (%v)", notices, err)
	}
	if n, err := s.Acknowledge(ctx, b, shared.ID, []int64{id}); err != nil || n != 0 {
		t.Fatalf("other session acknowledgment: %d (%v)", n, err)
	}
	newB := initSession("demo.second", "-session", "second")
	if _, err := s.Authenticate(ctx, b); !errors.Is(err, board.ErrUnauthenticated) {
		t.Fatalf("second session's old token: %v", err)
	}
	if _, err := s.Authenticate(ctx, newB); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{1, 0} {
		if n, err := s.Acknowledge(ctx, a, shared.ID, []int64{id}); err != nil || n != want {
			t.Fatalf("posting session acknowledgment: got %d (%v), want %d", n, err, want)
		}
	}
}

func TestInitRejectsUnusableProject(t *testing.T) {
	s, cfg := newInitService(t)
	if err := initCommand(context.Background(), cfg, s, "/", nil, os.Stderr, os.Stderr); err == nil {
		t.Fatal("expected an error without a project name")
	}
}

func TestInitRejectsTokenDirectoryOutsideDataDir(t *testing.T) {
	ctx := context.Background()
	s, cfg := newInitService(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(cfg.DataDir, "tokens")); err != nil {
		t.Fatal(err)
	}
	if err := initCommand(ctx, cfg, s, "/work/demo", nil, io.Discard, io.Discard); err == nil {
		t.Fatal("init accepted a token directory outside its data directory")
	}
	files, err := os.ReadDir(outside)
	if err != nil || len(files) != 0 {
		t.Fatalf("outside directory was modified: %v (%v)", files, err)
	}
}

func TestConcurrentInitLeavesOneLiveCredential(t *testing.T) {
	ctx := context.Background()
	s, cfg := newInitService(t)
	secondDB, err := store.Open(ctx, cfg.DatabasePath())
	if err != nil {
		t.Fatal(err)
	}
	defer secondDB.Close()
	second, err := board.New(secondDB, cfg.Settings())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, service := range []*board.Service{s, second} {
		wg.Go(func() {
			errs <- initCommand(ctx, cfg, service, "/work/demo", nil, io.Discard, io.Discard)
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	tokens, err := s.Tokens(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 2 || tokens[0].Revoked == tokens[1].Revoked {
		t.Fatalf("expected one active and one superseded credential: %+v", tokens)
	}
	secret, err := resolveToken(cfg, func(string) string { return "" }, "/work/demo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, board.Bearer(secret)); err != nil {
		t.Fatalf("credential on disk is not live: %v", err)
	}
}

func TestProjectName(t *testing.T) {
	cases := map[string]string{
		"/a/b/takk":                      "takk",
		"/a/My Project!":                 "My-Project",
		"/a/..weird..":                   "weird",
		"/a/" + strings.Repeat("x", 300): strings.Repeat("x", 100),
		"/":                              "",
	}
	for in, want := range cases {
		if got := projectName(in); got != want {
			t.Errorf("projectName(%q)=%q want %q", in, got, want)
		}
	}
}

func TestResolveMCPToken(t *testing.T) {
	prefix := brand.EnvPrefix()
	dir := t.TempDir()
	cfg := config.Config{DataDir: dir}
	write := func(path, value string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{}
	get := func(k string) string { return env[k] }
	if _, err := resolveToken(cfg, get, "/w/proj"); err == nil {
		t.Fatal("expected an error with no credential")
	}
	write(tokenFilePath(cfg, "proj"), "from-project")
	if v, err := resolveToken(cfg, get, "/w/proj"); err != nil || v != "from-project" {
		t.Fatalf("project file: %q %v", v, err)
	}
	explicit := filepath.Join(dir, "explicit")
	write(explicit, "from-file")
	env[prefix+"TOKEN_FILE"] = explicit
	if v, _ := resolveToken(cfg, get, "/w/proj"); v != "from-file" {
		t.Fatalf("token file variable: %q", v)
	}
	env[prefix+"TOKEN"] = "from-env"
	if v, _ := resolveToken(cfg, get, "/w/proj"); v != "from-env" {
		t.Fatalf("token variable: %q", v)
	}
}
