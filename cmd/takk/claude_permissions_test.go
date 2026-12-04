package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestClaudeToolPermission(t *testing.T) {
	for _, test := range []struct {
		name        string
		answer      string
		preexisting bool
	}{
		{name: "accept and remove", answer: "allow"},
		{name: "remember decline", answer: "decline"},
		{name: "keep manually added rule", answer: "allow", preexisting: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("CLAUDE_CONFIG_DIR", "")
			dir := filepath.Join(home, ".claude")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "settings.json")
			const rule = "mcp__plugin_takk_takk__*"
			allow := []any{"Read", "mcp__another_server__*"}
			if test.preexisting {
				allow = append(allow, rule)
			}
			settings := map[string]any{
				"theme": "dark",
				"permissions": map[string]any{
					"allow": allow, "ask": []any{"Bash(curl:*)"}, "deny": []any{"Edit(./.env)"},
				},
			}
			if err := os.WriteFile(path, mustJSON(settings), 0600); err != nil {
				t.Fatal(err)
			}
			check := func(expected map[string]any) {
				t.Helper()
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				var got map[string]any
				if err := json.Unmarshal(raw, &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, expected) {
					t.Fatalf("settings = %#v, want %#v", got, expected)
				}
			}
			offers := 0
			choose := func() string {
				offers++
				return test.answer
			}
			for range 2 {
				if err := manageClaudePermission(t.Context(), false, choose); err != nil {
					t.Fatal(err)
				}
			}
			wantOffers := 1
			if test.preexisting {
				wantOffers = 0
			}
			if offers != wantOffers {
				t.Fatalf("permission offers = %d, want %d", offers, wantOffers)
			}
			if test.answer == "allow" && !test.preexisting {
				settings["permissions"].(map[string]any)["allow"] = append(allow, rule)
			}
			check(settings)
			if err := manageClaudePermission(t.Context(), true, nil); err != nil {
				t.Fatal(err)
			}
			settings["permissions"].(map[string]any)["allow"] = allow
			check(settings)
		})
	}
}
