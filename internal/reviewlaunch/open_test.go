package reviewlaunch

import (
	"context"
	"net/url"
	"testing"
	"time"
)

func TestReuseHandsOffSelectionToExistingDocument(t *testing.T) {
	for _, query := range []string{"board=4&item=7", ""} {
		link := "https://review.example/decide?" + query + "#ticket=launch-ticket"
		if !reuse(t.Context(), link, func(ctx context.Context, page, fragment string) (string, error) {
			if page != "https://review.example/decide" {
				t.Fatalf("matching page = %q", page)
			}
			values, err := url.ParseQuery(fragment[1:])
			if err != nil || values.Get("ticket") != "launch-ticket" || !values.Has("launch") || values.Get("launch") != query {
				t.Fatalf("handoff fragment = %q, %v", fragment, err)
			}
			until, ok := ctx.Deadline()
			if !ok || time.Until(until) > 1500*time.Millisecond {
				t.Fatal("tab reuse has no bounded deadline")
			}
			return "reused\n", nil
		}) {
			t.Fatal("a reported reuse should suppress the fallback opener")
		}
	}
}

func TestReuseFallsBackWhenBrowserCannotReuseLink(t *testing.T) {
	const link = "https://review.example/decide#ticket=launch-ticket"
	for _, status := range []string{"unsupported", "no-match", "denied", ""} {
		if reuse(t.Context(), link, func(context.Context, string, string) (string, error) {
			return status, nil
		}) {
			t.Fatalf("browser status %q should allow the normal opener", status)
		}
	}
	if reuse(t.Context(), "https://review.example/decide-other#ticket=launch-ticket", func(context.Context, string, string) (string, error) {
		t.Fatal("tab reuse ran for a different path")
		return "", nil
	}) {
		t.Fatal("tab reuse accepted a different path")
	}
}
