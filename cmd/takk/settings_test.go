package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/argus-foundry/takk/internal/config"
)

func TestSettingsApplyAndRestart(t *testing.T) {
	t.Setenv("TAKK_CONFIG", "")
	t.Setenv("TAKK_PORT", "")
	t.Setenv("TAKK_LISTEN_ADDRESS", "")
	cfg := config.Defaults(t.TempDir())
	service, closeDB, err := openBoardService(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closeDB() })
	var installed bool
	var changes int
	env := setupEnvironment{
		serviceState: func(config.Config) (bool, bool, error) { return installed, true, nil },
		changeService: func(_ config.Config, enable bool) (<-chan error, error) {
			installed = enable
			changes++
			done := make(chan error, 1)
			done <- nil
			return done, nil
		},
	}
	settings := newServerSettings(cfg, service, env)
	update := func(key, value string) {
		t.Helper()
		_, err := settings.Update(t.Context(), map[string]json.RawMessage{key: json.RawMessage(value)})
		if err != nil {
			t.Fatalf("update %s: %v", key, err)
		}
	}

	update("keep_running", "true")
	if _, err := os.Stat(cfg.ConfigPath()); !os.IsNotExist(err) {
		t.Fatalf("expected no config file after changing login service: %v", err)
	}
	update("keep_running", "false")
	if changes != 2 || installed {
		t.Fatalf("service state = %t after %d changes", installed, changes)
	}
	update("board.mode", "\"session\"")
	update("port", "7667")
	if settings.running.Board.Mode != "session" || settings.running.Port != cfg.Port {
		t.Fatalf("running settings: %+v", settings.running)
	}
	view, err := settings.Read(t.Context())
	if err != nil || !strings.Contains(view.RestartCommand, " stop --data-dir ") ||
		!strings.Contains(view.RestartCommand, " start --data-dir ") {
		t.Fatalf("restart = %q, %v", view.RestartCommand, err)
	}
	reloaded, err := config.LoadFor(cfg.DataDir)
	if err != nil || reloaded.Port != 7667 || reloaded.Board.Mode != "session" {
		t.Fatalf("reloaded settings: %+v, %v", reloaded, err)
	}
	update("port", "7337")
	view, err = settings.Read(t.Context())
	if err != nil || view.RestartCommand != "" {
		t.Fatalf("restart after reverting: %q, %v", view.RestartCommand, err)
	}
}
