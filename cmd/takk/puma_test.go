package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
)

func TestConfigurePumaCommands(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("PATH", root)
	env := setupEnvironment{home: os.UserHomeDir, resolverDir: filepath.Join(root, "resolvers"), findPuma: func() error {
		_, err := exec.LookPath("puma-dev")
		return err
	}}
	check := func(want board.SetupDomainCommands) {
		t.Helper()
		commands, err := env.pumaCommands()
		if err != nil || commands != want {
			t.Fatalf("setup commands: %+v (%v), want %+v", commands, err, want)
		}
	}
	if err := env.configurePuma(7337); err != nil {
		t.Fatal(err)
	}
	check(board.SetupDomainCommands{Install: "brew install puma-dev", Resolver: "sudo puma-dev -setup -d test:board", Launch: "puma-dev -install -d test:board"})
	mapping := filepath.Join(root, ".puma-dev", brand.Name)
	if contents, err := os.ReadFile(mapping); err != nil || string(contents) != "7337\n" {
		t.Fatalf("mapping: %q (%v)", contents, err)
	}
	launchAgents := filepath.Join(root, "Library", "LaunchAgents")
	if err := os.MkdirAll(launchAgents, 0700); err != nil {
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
	want := board.SetupDomainCommands{Install: "brew install puma-dev", Resolver: "sudo puma-dev -setup -d test:local:board", Launch: "puma-dev -install -d test:local:board"}
	check(want) // A stale launch agent does not install the binary.
	if err := os.WriteFile(filepath.Join(root, "puma-dev"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	want.Install = ""
	check(want)
	writePlist("test:local:board")
	want.Launch = ""
	check(want)
	if err := os.Mkdir(env.resolverDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.resolverDir, "board"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	check(board.SetupDomainCommands{})
	writePlist("test:local")
	check(board.SetupDomainCommands{Launch: "puma-dev -install -d test:local:board"})
}
