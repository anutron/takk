package config

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestSettingsRegistry(t *testing.T) {
	cfg := Defaults(t.TempDir())
	seen := map[string]bool{}
	for _, field := range SettingFields(cfg, cfg) {
		if seen[field.Key] || field.Label == "" || field.Description == "" || field.Type == "" ||
			!reflect.DeepEqual(field.Value, field.Default) {
			t.Fatalf("invalid descriptor: %+v", field)
		}
		seen[field.Key] = true
	}
	for _, key := range []string{"setup.address", "board.mode", "board.name", "board.namespace", "board.allow_override",
		"kinds", "setup.wake", "keep_running", "listen_address", "port", "event_retention", "tls_cert_file", "tls_key_file"} {
		if !seen[key] {
			t.Errorf("missing %s", key)
		}
	}
	for key, value := range map[string]string{"port": "0", "setup.wake": "null", "kinds": "[\"bogus\"]", "bogus": "true"} {
		if _, _, err := ChangeSettings(cfg, map[string]json.RawMessage{key: json.RawMessage(value)}); err == nil {
			t.Errorf("accepted %s = %s", key, value)
		}
	}
	if _, _, err := ChangeSettings(cfg, map[string]json.RawMessage{"listen_address": json.RawMessage(`"0.0.0.0"`)}); err == nil {
		t.Fatal("accepted nonlocal listener without TLS")
	}
}

func TestSettingsTOMLRoundTrip(t *testing.T) {
	cfg := Defaults(t.TempDir())
	t.Setenv("TAKK_CONFIG", "")
	t.Setenv("TAKK_PORT", "")
	t.Setenv("TAKK_LISTEN_ADDRESS", "")
	original := `# File header
port = 7337 # Keep port comment
"setup.wake" = 'unrelated dotted key'
kinds = [
  "decision",
  "todo",
] # Keep kinds comment

[board]
allow_override = true # Keep board comment
name = "Existing"

[unrecognized]
value = 'unchanged'
`
	if err := os.WriteFile(cfg.ConfigPath(), []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	updates := map[string]any{"port": 7441, "board.allow_override": false, "board.mode": "named",
		"kinds": []string{"action", "todo"}, "setup.wake": false}
	if err := SaveSettings(cfg.ConfigPath(), updates); err != nil {
		t.Fatal(err)
	}
	saved, err := LoadFor(cfg.DataDir)
	if err != nil || saved.Port != 7441 || saved.Board.AllowOverride || saved.Board.Name != "Existing" ||
		saved.Board.Mode != "named" || saved.Setup.Wake || !reflect.DeepEqual(saved.Kinds, []string{"action", "todo"}) {
		t.Fatalf("round trip: %+v, %v", saved, err)
	}
	raw, err := os.ReadFile(cfg.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"# File header", "# Keep port comment", "# Keep kinds comment", "# Keep board comment", "\"setup.wake\" = 'unrelated dotted key'", "[unrecognized]\nvalue = 'unchanged'"} {
		if !strings.Contains(string(raw), fragment) {
			t.Errorf("lost %q:\n%s", fragment, raw)
		}
	}
}
