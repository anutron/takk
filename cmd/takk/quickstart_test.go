package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/argus-foundry/takk/internal/config"
)

func TestOfferClaude(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	t.Setenv("PATH", home)
	cfg := config.Config{DataDir: "/demo/data", Port: 7337}
	marker := filepath.Join(home, "commands")
	t.Setenv("CLAUDE_MARKER", marker)
	const install = "plugin install takk --marketplace argus-foundry/takk --scope user"
	const prompt = "Install the Claude Code plugin? [y/N] "
	run := func(input string) string {
		var out bytes.Buffer
		offerClaude(t.Context(), cfg, "/demo/checkout", "/demo/checkout/bin", false, true,
			bufio.NewReader(strings.NewReader(input)), &out)
		return out.String()
	}
	if got := run("yes\n"); !strings.Contains(got, "Claude Code CLI unavailable") {
		t.Fatalf("missing CLI guidance: %q", got)
	}
	fake := `#!/bin/sh
printf '%s\n' "$*" >> "$CLAUDE_MARKER"
case "$*" in
    'plugin list --json') printf '%s\n' '[]' ;;
    'plugin install takk --marketplace argus-foundry/takk --scope user') ;;
    *) exit 2 ;;
esac
`
	if err := os.WriteFile(filepath.Join(home, "claude"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	transcript := run("\n")
	before, _, ok := strings.Cut(transcript, prompt)
	if !ok || !strings.Contains(before, "  claude "+install+"\n") || !strings.Contains(before, "claude --plugin-dir") {
		t.Fatalf("missing preview before consent: %q", transcript)
	}
	t.Logf("Plugin prompt transcript\n%s", transcript)
	commands, err := os.ReadFile(marker)
	if err != nil || string(commands) != "plugin list --json\n" {
		t.Fatalf("default decline commands = %q (%v)", commands, err)
	}
	if got := run("yes\n"); !strings.Contains(got, "Claude Code plugin installed.") {
		t.Fatalf("accepted offer did not install: %q", got)
	}
	commands, err = os.ReadFile(marker)
	if want := "plugin list --json\nplugin list --json\n" + install + "\n"; err != nil || string(commands) != want {
		t.Fatalf("accepted offer commands = %q, want %q (%v)", commands, want, err)
	}
}
