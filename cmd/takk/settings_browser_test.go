//go:build e2e

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/brand"
)

func TestSettingsInChromium(t *testing.T) {
	prefix := brand.EnvPrefix()
	if os.Getenv(prefix+"E2E_BROWSER") != "1" {
		t.Skip("set TAKK_E2E_BROWSER=1 with Playwright and Chromium available")
	}
	node, err := exec.LookPath("node")
	browserCheck(t, err)
	root := t.TempDir()
	home := filepath.Join(root, "home")
	browserCheck(t, os.MkdirAll(home, 0700))
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	t.Setenv(prefix+"CONFIG", "")
	t.Setenv(prefix+"LISTEN_ADDRESS", "")
	t.Setenv(prefix+"PORT", "")
	data := map[string]any{
		"desktop":        launchOnboardingBrowserFixture(t, root, home, filepath.Join(root, "bin")),
		"phone":          launchOnboardingBrowserFixture(t, root, home, filepath.Join(root, "bin")),
		"executablePath": os.Getenv(prefix + "E2E_CHROMIUM"),
		"screenshots":    os.Getenv(prefix + "E2E_SCREENSHOTS"),
	}
	payload, err := json.Marshal(data)
	browserCheck(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "../../e2e/settings.cjs")
	cmd.Stdin = bytes.NewReader(payload)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("settings browser checks: %v\n%s", err, out)
	}
}
