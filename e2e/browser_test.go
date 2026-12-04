//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/anutron/takk/internal/board"
	"github.com/anutron/takk/internal/brand"
)

func TestDecideInChromium(t *testing.T) {
	prefix := brand.EnvPrefix()
	if os.Getenv(prefix+"E2E_BROWSER") != "1" {
		t.Skipf("set %sE2E_BROWSER=1 with Playwright and Chromium available", prefix)
	}
	node, err := exec.LookPath("node")
	check(t, err)
	script, err := filepath.Abs("decide.cjs")
	check(t, err)
	f, _ := setup(t)
	f.enableCustomKind(t)
	agent := f.httpMCP(t)
	stale := call[board.Item](t, agent, "board_post", decision("Stale browser decision"))
	accepted := call[board.Item](t, agent, "board_post", decision("Accepted browser decision"))
	custom := call[board.Item](t, agent, "board_post", args{
		"kind": "trial/check", "subject": "Browser custom kind",
		"body":   "<img src=x onerror=alert(1)> javascript:alert(1)",
		"fields": args{"detail": "**Review required**"},
	})
	input, err := json.Marshal(args{
		"launch": f.reviewURL(t).String(), "responsePath": f.boardPath + "/responses",
		"agent": f.agent, "stale": stale, "accepted": accepted, "custom": custom,
		"executablePath": os.Getenv(prefix + "E2E_CHROMIUM"),
	})
	check(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, script)
	cmd.Env = slices.Clone(f.env)
	for _, key := range []string{"NODE_PATH", "PLAYWRIGHT_BROWSERS_PATH"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	cmd.Stdin = bytes.NewReader(input)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("headless Decide checks: %v\n%s", err, output)
	}
	page := call[answers](t, agent, "board_answers", args{"board_id": f.boardID})
	if len(page.Notices) != 1 || len(page.Notices[0].Feedback) != 1 ||
		page.Notices[0].Feedback[0].ItemID != accepted.ID {
		t.Fatalf("browser retry did not yield exactly one answer: %+v", page.Notices)
	}
}
