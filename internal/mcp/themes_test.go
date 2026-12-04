package mcp

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/theme"
)

func TestThemeTools(t *testing.T) {
	f := setup(t)
	dir := t.TempDir()
	store := theme.Store{DataDir: dir}
	var active string
	server := httptest.NewServer(NewHandlerWithThemes(f.service, ThemeTools{Store: store, Activate: func(_ context.Context, id string) error {
		active = id
		return nil
	}}))
	t.Cleanup(server.Close)
	session := connectHTTP(t, server, f.agent.Secret)
	schema := output[themeSchema](t, call(t, session, "theme_schema", nil))
	if len(schema.Builtins) != 8 || len(schema.Tokens) != len(theme.Tokens()) ||
		schema.FontStacks["serif"] == "" || schema.Format == "" {
		t.Fatalf("incomplete schema: %+v", schema)
	}
	skill, err := os.ReadFile("../../plugin/skills/theme-authoring/SKILL.md")
	must(t, err)
	for _, tool := range []string{"theme_schema", "theme_validate", "theme_install", "theme_list"} {
		if !strings.Contains(string(skill), "`"+tool+"`") {
			t.Errorf("plugin skill omits %s", tool)
		}
	}
	const base = "name = 'Reading room'\nextends = 'bookish'\n[tokens]\n"
	const bad = base + "bg = 'url(https://example.test/style)'\n"
	validation := output[themeValidation](t, call(t, session, "theme_validate", args{"toml": bad}))
	if validation.Valid || len(validation.Errors) == 0 {
		t.Fatalf("invalid TOML accepted: %+v", validation)
	}
	validation = output[themeValidation](t, call(t, session, "theme_validate", args{"toml": base + "ink = '#fff9ed'\n"}))
	if !validation.Valid || len(validation.Warnings) == 0 {
		t.Fatalf("low contrast had no warning: %+v", validation)
	}
	if _, err := os.Stat(filepath.Join(dir, "themes")); !os.IsNotExist(err) {
		t.Fatalf("validate touched the theme directory: %v", err)
	}
	requireError(t, call(t, session, "theme_install", args{"name": "room", "toml": bad, "activate": true}), "invalid color")
	requireError(t, call(t, session, "theme_install", args{"name": "../escaped", "toml": base}), "filename")
	install := args{"name": "room", "toml": base + "accent = '#5b3925'\n"}
	human := connectHTTP(t, server, f.human.Secret)
	requireError(t, call(t, human, "theme_install", install), board.ErrForbidden.Error())
	boardRow := output[board.Board](t, call(t, session, "board_create", args{"name": "Scoped"}))
	agent, err := f.service.Authenticate(t.Context(), board.Bearer(f.agent.Secret))
	must(t, err)
	scope, err := f.service.CreateToken(t.Context(), agent, time.Time{}, boardRow.ID)
	must(t, err)
	scoped := connectHTTP(t, server, scope.Secret)
	requireError(t, call(t, scoped, "theme_install", install), board.ErrForbidden.Error())
	first := output[themeInstallation](t, call(t, session, "theme_install", install))
	if first.Activated || first.Theme.ID != "custom-room" || active != "" {
		t.Fatalf("unrequested activation: %+v, %q", first, active)
	}
	requireError(t, call(t, session, "theme_install", args{"name": "room", "toml": base, "activate": true}), "already exists")
	if active != "" || store.Get("custom-room").Tokens["accent"] != "#5b3925" {
		t.Fatal("overwrite refusal changed the stored theme or activated it")
	}
	install["replace"], install["activate"] = true, true
	install["toml"] = base + "accent = '#62412b'\n"
	replaced := output[themeInstallation](t, call(t, session, "theme_install", install))
	if !replaced.Activated || active != "custom-room" {
		t.Fatalf("expected activation: %+v, %q", replaced, active)
	}
	list := output[themeListing](t, call(t, session, "theme_list", nil))
	if len(list.Custom) != 1 || list.Custom[0].Tokens["accent"] != "#62412b" {
		t.Fatalf("wrong installed theme: %+v", list.Custom)
	}
}
