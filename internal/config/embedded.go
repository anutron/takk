package config

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/BurntSushi/toml"
	"github.com/argus-foundry/takk/internal/board"
)

// embeddedKeys are the registry settings an embedded host's Settings page
// shows. Each applies live; the host owns the listener and process lifecycle.
var embeddedKeys = []string{themeKey, "board.mode", "board.name", "board.allow_override", "kinds", "event_retention"}

// EmbeddedSetting reports whether an embedded Settings page accepts key.
func EmbeddedSetting(key string) bool { return slices.Contains(embeddedKeys, key) }

// EmbeddedConfig returns the effective embedded configuration: the host's
// startup settings with service defaults filled in, replaced by any embedded
// setting saved in the configuration file at path.
func EmbeddedConfig(dir, path string, host board.Settings, appearance ThemePreference) (Config, error) {
	cfg := Defaults(dir)
	if host.Mode != "" {
		cfg.Board.Mode = host.Mode
	}
	if host.Namespace != "" {
		cfg.Board.Namespace = host.Namespace
	}
	cfg.Board.Name = host.Name
	cfg.Board.AllowOverride = host.AllowOverride
	if host.EnabledKinds != nil {
		cfg.Kinds = slices.Clone(host.EnabledKinds)
	}
	if host.EventRetention != 0 {
		cfg.EventRetention = host.EventRetention
	}
	cfg.TrustedOrigins = slices.Clone(host.TrustedOrigins)
	cfg.TrustForwardedHeaders = host.TrustForwardedHeaders
	saved := cfg
	if _, err := toml.DecodeFile(path, &saved); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("could not read configuration from %q", path)
	}
	for _, setting := range registry {
		if EmbeddedSetting(setting.Key) && setting.Key != themeKey {
			setting.copy(&cfg, saved)
		}
	}
	cfg.Theme = appearance.Read()
	return cfg, nil
}

// EmbeddedFields describes the embedded settings in registry order.
func EmbeddedFields(cfg Config) []SettingField {
	var fields []SettingField
	for _, field := range SettingFields(cfg, cfg) {
		if EmbeddedSetting(field.Key) {
			fields = append(fields, field)
		}
	}
	return fields
}

// EmbeddedSettings converts cfg to board settings, keeping the host's
// session board limit, which the configuration file does not store.
func EmbeddedSettings(cfg Config, host board.Settings) board.Settings {
	settings := cfg.Settings()
	settings.HumanSessionBoardLimit = host.HumanSessionBoardLimit
	return settings
}

// DisplayNameKey stores the owner's display name saved from embedded Settings.
const DisplayNameKey = "display_name"

// SavedDisplayName returns the display name saved in the configuration file
// at path, or an empty string.
func SavedDisplayName(path string) (string, error) {
	var saved struct {
		DisplayName string `toml:"display_name"`
	}
	if _, err := toml.DecodeFile(path, &saved); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("could not read configuration from %q", path)
	}
	return saved.DisplayName, nil
}
