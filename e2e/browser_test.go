//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
)

func TestDecideInChromium(t *testing.T) {
	requireChromium(t)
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
	runBrowser(t, f, "decide.cjs", args{
		"launch": f.reviewURL(t).String(), "responsePath": f.boardPath + "/responses",
		"agent": f.agent, "stale": stale, "accepted": accepted, "custom": custom,
	})
	page := call[answers](t, agent, "board_answers", args{"board_id": f.boardID})
	if len(page.Notices) != 1 || len(page.Notices[0].Feedback) != 1 ||
		page.Notices[0].Feedback[0].ItemID != accepted.ID {
		t.Fatalf("browser retry did not yield exactly one answer: %+v", page.Notices)
	}
}

func requireChromium(t *testing.T) {
	t.Helper()
	prefix := brand.EnvPrefix()
	if os.Getenv(prefix+"E2E_BROWSER") != "1" {
		t.Skipf("set %sE2E_BROWSER=1 with Playwright and Chromium available", prefix)
	}
}

func runBrowser(t *testing.T, f *fixture, file string, fixture args) {
	t.Helper()
	node, err := exec.LookPath("node")
	check(t, err)
	script, err := filepath.Abs(file)
	check(t, err)
	prefix := brand.EnvPrefix()
	fixture["executablePath"] = os.Getenv(prefix + "E2E_CHROMIUM")
	fixture["screenshots"] = os.Getenv(prefix + "E2E_SCREENSHOTS")
	input, err := json.Marshal(fixture)
	check(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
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
}

func TestDecideInteractionsInChromium(t *testing.T) {
	requireChromium(t)
	f, _ := setup(t)
	post := func(path string, input args) board.Item {
		return decode[board.Item](t, f.rest(t, f.client, "POST", path+"/items", f.admin, "", 201, input))
	}
	second := decode[board.Board](t, f.rest(t, f.client, "POST", "/api/v1/boards", f.admin, "", 201,
		args{"name": "Customer login analytics"}))
	secondPath := fmt.Sprintf("/api/v1/boards/%d", second.ID)
	f.rest(t, f.client, "PUT", secondPath+"/members/reviewer", f.admin, "", 204, args{"allowed": true})
	post(secondPath, args{"kind": "fyi", "subject": "Second board update", "body": "The rollout dashboard is ready."})
	for n := 1; n <= 12; n++ {
		label := fmt.Sprintf("Secondary item %02d", n)
		post(secondPath, args{"kind": "decision", "subject": label})
		post(secondPath, args{"kind": "action", "subject": label, "fields": args{"blocking": false}})
		post(secondPath, args{"kind": "todo", "subject": label})
		if n < 12 {
			post(secondPath, args{"kind": "fyi", "subject": label})
		}
	}
	first := post(f.boardPath, decision("How should we roll out the new sign-in?"))
	next := post(f.boardPath, decision("When should we start the pilot?"))
	update := post(f.boardPath, args{"kind": "fyi", "subject": "Pilot feedback", "body": "Hello **bold** and plain text. The pilot is ready."})
	blocking := post(f.boardPath, args{"kind": "action", "subject": "Review the sign-in checklist", "body": "Confirm that the pilot is ready.", "fields": args{"blocking": true}})
	action := post(f.boardPath, args{"kind": "action", "subject": "Check the rollout dashboard", "fields": args{"blocking": false}})
	todo := post(f.boardPath, args{"kind": "todo", "subject": "Prepare the next pilot"})
	post(f.boardPath, args{"kind": "todo", "subject": "Collect sign-in feedback"})
	for _, item := range []board.Item{
		post(f.boardPath, args{"kind": "fyi", "subject": "Parked update"}),
		post(f.boardPath, args{"kind": "action", "subject": "Parked action", "fields": args{"blocking": false}}),
	} {
		f.rest(t, f.client, "PATCH", fmt.Sprintf("/api/v1/items/%d/attention", item.ID), f.admin, "", 200,
			args{"deferred": true, "expected_revision": item.Revision})
	}
	launch := func() string {
		token := decode[struct{ Ticket string }](t, f.rest(t, f.client, "POST", "/api/v1/human-tickets", f.human, "", 201,
			args{"board_ids": []int64{f.boardID, second.ID}}))
		fragment := url.Values{"ticket": {token.Ticket}, "board": {fmt.Sprint(f.boardID)}}
		return f.origin + "/decide#" + fragment.Encode()
	}
	runBrowser(t, f, "decide-interactions.cjs", args{
		"desktopLaunch": launch(), "phoneLaunch": launch(), "narrowLaunch": launch(),
		"boardPath": f.boardPath, "admin": f.admin, "first": first, "next": next, "update": update,
		"blocking": blocking, "action": action, "todo": todo, "secondBoard": second,
	})
}
