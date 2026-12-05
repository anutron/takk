package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/argus-foundry/takk/internal/board"
)

func TestEmbeddedConfigUsesSavedBoardDefaultsOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	host := board.Settings{Namespace: "host", AllowOverride: true, EnabledKinds: []string{"todo"},
		TrustedOrigins: []string{"https://host.example"}, HumanSessionBoardLimit: 3}
	appearance := ThemePreference{Path: path, Default: "bookish"}
	cfg, err := EmbeddedConfig(dir, path, host, appearance)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Board.Mode != board.ProjectMode || !slices.Equal(cfg.Kinds, []string{"todo"}) || cfg.EventRetention != 10000 || cfg.Theme != "bookish" {
		t.Fatalf("defaults = %+v", cfg)
	}
	saved := "port = 9000\nkinds = ['fyi']\nevent_retention = 5\ntheme = 'ink'\n[board]\nnamespace = 'saved'\nallow_override = false\n"
	if err := os.WriteFile(path, []byte(saved), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err = EmbeddedConfig(dir, path, host, appearance)
	if err != nil {
		t.Fatal(err)
	}
	settings := EmbeddedSettings(cfg, host)
	if settings.Namespace != "host" || settings.AllowOverride || !slices.Equal(settings.EnabledKinds, []string{"fyi"}) ||
		settings.EventRetention != 5 || settings.HumanSessionBoardLimit != 3 || !slices.Equal(settings.TrustedOrigins, host.TrustedOrigins) {
		t.Fatalf("settings = %+v", settings)
	}
	if cfg.Port != 7337 || cfg.Theme != "ink" {
		t.Fatalf("port %d, theme %q", cfg.Port, cfg.Theme)
	}
	var keys []string
	for _, field := range EmbeddedFields(cfg) {
		keys = append(keys, field.Key)
	}
	if !slices.Equal(keys, embeddedKeys) {
		t.Fatalf("fields = %v", keys)
	}
}
