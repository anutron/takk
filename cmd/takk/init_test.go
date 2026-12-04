package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anutron/takk/internal/board"
	"github.com/anutron/takk/internal/brand"
	"github.com/anutron/takk/internal/config"
	"github.com/anutron/takk/internal/store"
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
}

func TestInitRejectsUnusableProject(t *testing.T) {
	s, cfg := newInitService(t)
	if err := initCommand(context.Background(), cfg, s, "/", nil, os.Stderr, os.Stderr); err == nil {
		t.Fatal("expected an error without a project name")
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
