package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/argus-foundry/takk/internal/brand"
)

func TestConfigurePumaCommands(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("PATH", root)
	env := setupEnvironment{home: os.UserHomeDir, resolverDir: filepath.Join(root, "resolvers")}
	want := "brew install puma-dev\nsudo puma-dev -setup -d test:board\npuma-dev -install -d test:board"
	if commands, err := env.configurePuma(7337); err != nil || commands != want {
		t.Fatalf("puma-dev absent: %q (%v)", commands, err)
	}
	mapping := filepath.Join(root, ".puma-dev", brand.Name)
	if contents, err := os.ReadFile(mapping); err != nil || string(contents) != "7337\n" {
		t.Fatalf("mapping: %q (%v)", contents, err)
	}
	launchAgents := filepath.Join(root, "Library", "LaunchAgents")
	if err := os.MkdirAll(launchAgents, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "puma-dev"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	plist := filepath.Join(launchAgents, "io.puma.dev.plist")
	writePlist := func(endings string) {
		t.Helper()
		if err := os.WriteFile(plist, []byte(`<plist><dict>
		<key>ProgramArguments</key><array><string>puma-dev</string><string>-d</string><string>`+endings+`</string></array>
		</dict></plist>`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	writePlist("test:local")
	want = "sudo puma-dev -setup -d test:local:board\npuma-dev -install -d test:local:board"
	if commands, err := env.configurePuma(7337); err != nil || commands != want {
		t.Fatalf("puma-dev already installed: %q (%v)", commands, err)
	}
	writePlist("test:local:board")
	if err := os.Mkdir(env.resolverDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.resolverDir, "board"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if commands, err := env.configurePuma(7337); err != nil || commands != "" {
		t.Fatalf("board resolver already present: %q (%v)", commands, err)
	}
}
