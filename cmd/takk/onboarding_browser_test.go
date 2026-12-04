//go:build e2e

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
)

type onboardingBrowserFixture struct {
	Launch   string `json:"launch"`
	Origin   string `json:"origin"`
	Agent    string `json:"agent"`
	Config   string `json:"config"`
	Mapping  string `json:"mapping"`
	Healthy  string `json:"healthy"`
	Binary   string `json:"binary"`
	Resolver string `json:"resolver"`
	Plist    string `json:"plist"`
	Port     int    `json:"port"`
}

type fakeDomainHealth struct {
	marker string
	data   string
}

func (f fakeDomainHealth) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.String() != "https://"+brand.DomainHost+"/healthz" {
		return nil, errors.New("unexpected health URL")
	}
	if _, err := os.Stat(f.marker); err != nil {
		return nil, err
	}
	instance, err := readServer(f.data)
	if err != nil {
		return nil, err
	}
	headers := make(http.Header)
	headers.Set(instanceHeader, instance.instance())
	return &http.Response{StatusCode: http.StatusNoContent, Header: headers, Body: http.NoBody}, nil
}

func TestOnboardingInChromium(t *testing.T) {
	if os.Getenv(brand.EnvPrefix()+"E2E_BROWSER") != "1" {
		t.Skip("set TAKK_E2E_BROWSER=1 with Playwright and Chromium available")
	}
	node, err := exec.LookPath("node")
	browserCheck(t, err)
	root := t.TempDir()
	fakeBin, home := filepath.Join(root, "bin"), filepath.Join(root, "home")
	launchAgents := filepath.Join(home, "Library", "LaunchAgents")
	browserCheck(t, os.MkdirAll(launchAgents, 0700))
	browserCheck(t, os.Mkdir(fakeBin, 0700))
	for _, name := range []string{"claude", "sudo"} {
		browserCheck(t, os.WriteFile(filepath.Join(fakeBin, name), []byte("#!/bin/sh\nexit 99\n"), 0700))
	}
	browserCheck(t, os.WriteFile(filepath.Join(launchAgents, "io.puma.dev.plist"), []byte(
		`<?xml version="1.0"?><plist><dict><key>ProgramArguments</key><array>
		<string>/fake/puma-dev</string><string>-d</string><string>test</string>
		</array></dict></plist>`), 0600))
	t.Setenv("HOME", home)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	t.Setenv(brand.EnvPrefix()+"CONFIG", "")
	t.Setenv(brand.EnvPrefix()+"LISTEN_ADDRESS", "127.0.0.1")

	desktop := launchOnboardingBrowserFixture(t, root, home, fakeBin)
	fixtures := map[string]any{
		"desktop":        desktop,
		"phone":          launchOnboardingBrowserFixture(t, root, home, fakeBin),
		"executablePath": os.Getenv(brand.EnvPrefix() + "E2E_CHROMIUM"),
		"screenshots":    os.Getenv(brand.EnvPrefix() + "E2E_SCREENSHOTS"),
	}
	payload, err := json.Marshal(fixtures)
	browserCheck(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "../../e2e/onboarding.cjs")
	cmd.Stdin = bytes.NewReader(payload)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("onboarding browser checks: %v\n%s", err, out)
	}
	t.Setenv(brand.EnvPrefix()+"PORT", strconv.Itoa(desktop.Port))
	setup, err := prepareQuickstart(t.Context(), filepath.Dir(desktop.Config), "example-project", io.Discard, false)
	browserCheck(t, err)
	link, err := setup.reviewLink(t.Context())
	browserCheck(t, err)
	if !strings.HasPrefix(link, "https://"+brand.DomainHost+"/decide?") {
		t.Fatal("fresh review link did not adopt the confirmed HTTPS origin")
	}
	checkDomainReview(t, desktop.Origin, link)
}

func checkDomainReview(t *testing.T, listener, link string) {
	t.Helper()
	launch, err := url.Parse(link)
	browserCheck(t, err)
	fragment, err := url.ParseQuery(launch.Fragment)
	browserCheck(t, err)
	call := func(method, path, origin string, body io.Reader, cookie *http.Cookie, want int) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, listener+path, body)
		browserCheck(t, err)
		req.Host = launch.Host // puma-dev forwards the original host to the HTTP listener.
		if origin != "" {
			req.Header.Set("Origin", origin)
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res, err := localClient.Do(req)
		browserCheck(t, err)
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s %s returned %d, want %d", method, path, res.StatusCode, want)
		}
		return res
	}
	call(http.MethodGet, "/api/v1/boards", "", nil, nil, http.StatusUnauthorized)
	payload, err := json.Marshal(map[string]string{"ticket": fragment.Get("ticket")})
	browserCheck(t, err)
	call(http.MethodPost, "/api/v1/human-sessions", listener, bytes.NewReader(payload), nil, http.StatusForbidden)
	session := call(http.MethodPost, "/api/v1/human-sessions", launch.Scheme+"://"+launch.Host, bytes.NewReader(payload), nil, http.StatusCreated)
	cookies := session.Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].Domain != "" {
		t.Fatal("expected a secure, HTTP-only cookie scoped to the preferred host")
	}
	call(http.MethodGet, "/api/v1/boards", "", nil, cookies[0], http.StatusOK)
}

func launchOnboardingBrowserFixture(t *testing.T, root, home, fakeBin string) onboardingBrowserFixture {
	t.Helper()
	data, err := os.MkdirTemp(root, "data-")
	browserCheck(t, err)
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	browserCheck(t, err)
	address := socket.Addr().(*net.TCPAddr)
	browserCheck(t, socket.Close())
	t.Setenv(brand.EnvPrefix()+"PORT", strconv.Itoa(address.Port))
	cfg, err := config.LoadFor(data)
	browserCheck(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	service, closeDB, err := openBoardService(ctx, cfg)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	ready := filepath.Join(data, "fake-domain-is-ready")
	resolverDir := filepath.Join(data, "resolvers")
	browserCheck(t, os.Mkdir(resolverDir, 0700))
	env := setupEnvironment{home: func() (string, error) { return home, nil }, resolverDir: resolverDir,
		findPuma: func() error { _, err := exec.LookPath(filepath.Join(fakeBin, "puma-dev")); return err },
		client:   &http.Client{Transport: fakeDomainHealth{marker: ready, data: data}}}
	exit := make(chan error, 1)
	go func() { exit <- runServerWithSetup(ctx, cfg, service, env) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-exit:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(8 * time.Second):
			t.Error("onboarding fixture did not stop")
		}
		browserCheck(t, closeDB())
	})
	deadline := time.Now().Add(5 * time.Second)
	for {
		record, err := readServer(data)
		if err == nil && record.request(t.Context(), http.MethodGet, "/healthz") == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("onboarding fixture did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	setup, err := prepareQuickstart(t.Context(), data, "example-project", io.Discard, true)
	browserCheck(t, err)
	link, err := setup.reviewLink(t.Context())
	browserCheck(t, err)
	token, err := os.ReadFile(tokenFilePath(cfg, "example-project"))
	browserCheck(t, err)
	return onboardingBrowserFixture{
		Launch: link, Origin: fmt.Sprintf("http://127.0.0.1:%d", address.Port), Agent: strings.TrimSpace(string(token)),
		Config: setup.configFile, Mapping: filepath.Join(home, ".puma-dev", brand.Name), Healthy: ready, Port: address.Port,
		Binary: filepath.Join(fakeBin, "puma-dev"), Resolver: filepath.Join(resolverDir, "board"),
		Plist: filepath.Join(home, "Library", "LaunchAgents", "io.puma.dev.plist"),
	}
}

func browserCheck(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
