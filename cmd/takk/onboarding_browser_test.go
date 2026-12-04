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

	"github.com/argus-foundry/takk/internal/board"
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
	t.Setenv(brand.EnvPrefix()+"LISTEN_ADDRESS", "")
	t.Setenv(brand.EnvPrefix()+"PORT", "")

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
	var status bytes.Buffer
	browserCheck(t, reportServer(t.Context(), filepath.Dir(desktop.Config), nil, &status))
	if !strings.Contains(status.String(), "Open Decide at https://"+brand.DomainHost) {
		t.Fatal("status did not adopt the confirmed HTTPS origin")
	}
	checkDomainReview(t, desktop.Origin, link, desktop.Healthy)
}

func checkDomainReview(t *testing.T, listener, link, healthyMarker string) {
	t.Helper()
	launch, err := url.Parse(link)
	browserCheck(t, err)
	fragment, err := url.ParseQuery(launch.Fragment)
	browserCheck(t, err)
	call := func(method, host, path, origin, csrf string, body io.Reader, cookie *http.Cookie, want int) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, listener+path, body)
		browserCheck(t, err)
		req.Host = host // puma-dev forwards the original host to the HTTP listener.
		if origin != "" {
			req.Header.Set("Origin", origin)
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		req.Header.Set("X-CSRF-Token", csrf)
		res, err := localClient.Do(req)
		browserCheck(t, err)
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s %s returned %d, want %d", method, path, res.StatusCode, want)
		}
		raw, err := io.ReadAll(res.Body)
		browserCheck(t, err)
		return res, raw
	}
	const boards, sessions = "/api/v1/boards", "/api/v1/human-sessions"
	const handoff = sessions + "/domain-handoff"
	local, err := url.Parse(listener)
	browserCheck(t, err)
	domain := launch.Scheme + "://" + launch.Host
	call(http.MethodGet, launch.Host, boards, "", "", nil, nil, http.StatusUnauthorized)
	payload, err := json.Marshal(map[string]string{"ticket": fragment.Get("ticket")})
	browserCheck(t, err)
	call(http.MethodPost, launch.Host, sessions, listener, "", bytes.NewReader(payload), nil, http.StatusForbidden)
	source, raw := call(http.MethodPost, local.Host, sessions, listener, "", bytes.NewReader(payload), nil, http.StatusCreated)
	var sourceSession board.HumanSession
	browserCheck(t, json.Unmarshal(raw, &sourceSession))
	sourceCookie := source.Cookies()[0]
	_, sourceBoards := call(http.MethodGet, local.Host, boards, "", "", nil, sourceCookie, http.StatusOK)
	call(http.MethodPost, local.Host, handoff, listener, sourceSession.CSRF, nil, nil, http.StatusUnauthorized)
	call(http.MethodPost, local.Host, handoff, domain, sourceSession.CSRF, nil, sourceCookie, http.StatusForbidden)
	call(http.MethodPost, local.Host, handoff, listener, "", nil, sourceCookie, http.StatusForbidden)
	browserCheck(t, os.Remove(healthyMarker))
	call(http.MethodPost, local.Host, handoff, listener, sourceSession.CSRF, nil, sourceCookie, http.StatusConflict)
	browserCheck(t, os.WriteFile(healthyMarker, nil, 0600))
	_, raw = call(http.MethodPost, local.Host, handoff, listener, sourceSession.CSRF, nil, sourceCookie, http.StatusCreated)
	var target struct{ URL string }
	browserCheck(t, json.Unmarshal(raw, &target))
	destination, err := url.Parse(target.URL)
	browserCheck(t, err)
	if destination.Scheme != launch.Scheme || destination.Host != launch.Host || destination.Path != "/decide" {
		t.Fatal("handoff did not target the verified domain")
	}
	handoffFragment, err := url.ParseQuery(destination.Fragment)
	browserCheck(t, err)
	payload, err = json.Marshal(map[string]string{"ticket": handoffFragment.Get("ticket")})
	browserCheck(t, err)
	call(http.MethodPost, local.Host, sessions, listener, "", bytes.NewReader(payload), nil, http.StatusUnauthorized)
	secure, raw := call(http.MethodPost, launch.Host, sessions, domain, "", bytes.NewReader(payload), nil, http.StatusCreated)
	var secureSession board.HumanSession
	browserCheck(t, json.Unmarshal(raw, &secureSession))
	if secureSession.PrincipalID != sourceSession.PrincipalID || !secureSession.ExpiresAt.Equal(sourceSession.ExpiresAt) {
		t.Fatal("handoff changed the principal or expiration")
	}
	cookies := secure.Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].Domain != "" {
		t.Fatal("expected a secure, HTTP-only cookie scoped to the preferred host")
	}
	_, targetBoards := call(http.MethodGet, launch.Host, boards, "", "", nil, cookies[0], http.StatusOK)
	if !bytes.Equal(sourceBoards, targetBoards) {
		t.Fatal("handoff changed the visible boards")
	}
	call(http.MethodPost, launch.Host, sessions, domain, "", bytes.NewReader(payload), nil, http.StatusUnauthorized)
}

func launchOnboardingBrowserFixture(t *testing.T, root, home, fakeBin string) onboardingBrowserFixture {
	t.Helper()
	data, err := os.MkdirTemp(root, "data-")
	browserCheck(t, err)
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	browserCheck(t, err)
	address := socket.Addr().(*net.TCPAddr)
	browserCheck(t, socket.Close())
	cfg := config.Defaults(data)
	cfg.Port = address.Port
	_, err = ensureLocalConfig(cfg)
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
