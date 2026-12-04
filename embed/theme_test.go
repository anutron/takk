package embed_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/argus-foundry/takk/embed"
)

func TestThemeIsRenderedAndPersistedPerDataDirectory(t *testing.T) {
	ctx := t.Context()
	options := embed.Options{DataDir: t.TempDir(), Theme: "bookish", RedirectRoot: true}
	check := func(server *embed.Server, want string) {
		t.Helper()
		if got := server.Theme(); got != want {
			t.Fatalf("Theme() = %q, want %q", got, want)
		}
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/decide", nil))
		page := response.Body.String()
		if response.Code != http.StatusOK || !strings.Contains(page, `<html lang="en" data-theme="`+want+`">`) ||
			strings.Contains(page, `id="settings-link"`) {
			t.Fatalf("embedded page did not render %q on the root", want)
		}
		response = httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/settings", nil))
		if response.Code != http.StatusNotFound {
			t.Fatal("embedded service mounted standalone Settings")
		}
	}
	service := parityValue(embed.New(ctx, options))
	t.Cleanup(func() { _ = service.Close() })
	check(service, "bookish")
	if err := service.SetTheme("springtime"); err != nil {
		t.Fatal(err)
	}
	if err := service.SetTheme(`"><script>`); err == nil {
		t.Fatal("accepted an invalid theme")
	}
	check(service, "springtime")
	if err := service.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := parityValue(embed.New(ctx, options))
	t.Cleanup(func() { _ = reopened.Close() })
	check(reopened, "springtime")
	independent := parityValue(embed.New(ctx, embed.Options{DataDir: t.TempDir()}))
	t.Cleanup(func() { _ = independent.Close() })
	check(independent, "prism")
}

func TestEmbeddedCustomThemeAndInvalidFileFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "themes"), 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "themes", "reading-room.toml")
	write := func(color string) {
		t.Helper()
		raw := "name = 'Reading room'\nextends = 'bookish'\n[tokens]\nink = '" + color + "'\n"
		if err := os.WriteFile(file, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("#312421")
	app := parityValue(embed.New(t.Context(), embed.Options{DataDir: dir, Theme: "custom-reading-room"}))
	t.Cleanup(func() { _ = app.Close() })
	request := func(path string) string {
		response := httptest.NewRecorder()
		app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, response.Code)
		}
		return response.Body.String()
	}
	checkBase := func() {
		if !strings.Contains(request("/decide"), `data-theme="bookish" data-custom-theme="custom-reading-room"`) {
			t.Fatal("the first paint did not reference the custom style and its base")
		}
	}
	checkBase()
	if !strings.Contains(request("/decide/custom-themes.css"), "--ink: #312421;") {
		t.Fatal("embedded stylesheet did not include the override")
	}
	write("url(https://example.test)")
	checkBase()
	if css := request("/decide/custom-themes.css"); css != "" {
		t.Fatalf("invalid theme rendered custom rules: %q", css)
	}
}
