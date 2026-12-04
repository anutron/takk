package config

import (
	"encoding/json"
	"fmt"

	"github.com/BurntSushi/toml"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/theme"
)

const DefaultTheme = theme.Default
const themeKey = "theme"

func ThemeChoices(custom []theme.Custom) []SettingOption {
	var options []SettingOption
	for _, builtin := range theme.Builtins() {
		options = append(options, SettingOption{builtin.ID, builtin.Name})
	}
	options = append(options, SettingOption{"system", "System"})
	for _, entry := range custom {
		options = append(options, SettingOption{entry.ID, entry.Name})
	}
	return options
}

func themeSetting() setting {
	s := field(themeKey, "Appearance", "Theme", "Preview a style, then save it for this board service.", DefaultTheme,
		func(c *Config) *string { return &c.Theme }, nil)
	s = choice(s, ThemeChoices(nil)...)
	decode := s.decode
	s.decode = func(c *Config, raw json.RawMessage) error {
		var id string
		if json.Unmarshal(raw, &id) == nil && theme.IsCustom(id) {
			if (theme.Store{DataDir: c.DataDir}).Get(id).ID == "" {
				return fmt.Errorf("custom theme does not exist")
			}
			c.Theme = id
			return nil
		}
		return decode(c, raw)
	}
	return s
}

func ResolveTheme(id string) string {
	if theme.IsChoice(id) {
		return id
	}
	return DefaultTheme
}

// ThemePreference reads and writes the same key and TOML file as the registry.
// Default is the host's startup preference when the file has no theme key.
type ThemePreference struct {
	Path    string
	Default string
	Store   theme.Store
}

func (p ThemePreference) Read() string {
	value := struct {
		Theme string `toml:"theme"`
	}{Theme: p.Default}
	if _, err := toml.DecodeFile(p.Path, &value); err != nil {
		return ResolveTheme(p.Default)
	}
	return ResolveTheme(value.Theme)
}

// PageTheme identifies the base stylesheet and an optional custom rule.
func (p ThemePreference) PageTheme() (base, custom string) {
	id := p.Read()
	if !theme.IsCustom(id) {
		return id, ""
	}
	entry := p.Store.Get(id)
	if entry.ID == "" {
		return DefaultTheme, ""
	}
	return entry.Extends, entry.ID
}

func (p ThemePreference) Save(id string) error {
	if !theme.IsChoice(id) || (theme.IsCustom(id) && p.Store.Get(id).ID == "") {
		return fmt.Errorf("%w: unknown theme %q", board.ErrInvalid, id)
	}
	return SaveSettings(p.Path, map[string]any{themeKey: id})
}
