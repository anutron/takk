package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
	"github.com/argus-foundry/takk/internal/service"
)

func TestLaunchAgentHandoff(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(brand.EnvPrefix()+"LAUNCHD", "")
	cfg := config.Defaults(t.TempDir())
	start := func(launchd bool) (serverRecord, func()) {
		t.Helper()
		lock, err := lockFile(t.Context(), filepath.Join(cfg.DataDir, "serve.lock"), false)
		if err != nil || lock == nil {
			t.Fatalf("could not acquire listener lock (launchd=%v): %v", launchd, err)
		}
		mux := http.NewServeMux()
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		t.Cleanup(func() { _ = lock.Close() })
		record, err := registerServer(cfg, server.URL)
		if err != nil {
			t.Fatal(err)
		}
		if record.Launchd != launchd {
			t.Fatalf("server Launchd = %v, want %v", record.Launchd, launchd)
		}
		mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set(instanceHeader, record.instance())
			w.WriteHeader(http.StatusNoContent)
		})
		stop := func() {
			_ = os.Remove(filepath.Join(cfg.DataDir, serverPIDFile))
			_ = lock.Close()
		}
		record.install(mux, stop)
		return record, stop
	}
	detached, _ := start(false)
	var launched serverRecord
	var stop func()
	var loaded bool
	agent := service.NewAgent(home, 501, func(_ context.Context, args ...string) ([]byte, error) {
		switch args[0] {
		case "print":
			if !loaded {
				return []byte("Could not find service"), errors.New("exit status 113")
			}
		case "bootstrap":
			if _, active, err := managedServer(t.Context(), cfg.DataDir); active || err != nil {
				t.Fatalf("detached server still owns the listener: %v", err)
			}
			loaded = true
			t.Setenv(brand.EnvPrefix()+"LAUNCHD", "1")
			launched, stop = start(true)
		case "bootout":
			loaded = false
			stop()
		case "kickstart":
			if !loaded {
				t.Fatal("kickstart called with service unloaded")
			}
		default:
			t.Fatalf("unexpected launchctl command: %v", args)
		}
		return nil, nil
	})
	binary := filepath.Join(home, "bin", brand.Name)
	record, err := installLocalService(t.Context(), &agent, cfg, binary)
	if err != nil || record.Origin != launched.Origin || record.Key == detached.Key {
		t.Fatalf("unexpected handoff result: %v %v", record.Origin, err)
	}
	var out strings.Builder
	if err := reportServer(t.Context(), cfg.DataDir, &agent, &out); err != nil || !strings.Contains(out.String(), "launchd") {
		t.Fatalf("running status %q (%v)", out.String(), err)
	}
	again, err := startAgent(t.Context(), &agent, cfg.DataDir)
	if err != nil || again.Key != launched.Key {
		t.Fatalf("start did not reuse the launchd process: %v", err)
	}
	if err := stopAgent(t.Context(), &agent, cfg.DataDir); err != nil || loaded {
		t.Fatalf("launchd job did not unload: %v", err)
	}
	if _, err := os.Stat(agent.Path); err != nil {
		t.Fatalf("stop did not leave the plist installed: %v", err)
	}
}

func TestRemoveLocalDataPreservesOtherFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"board.sqlite", "config.toml", "other.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := removeLocalData(dir); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"board.sqlite", "config.toml"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("expected %q to be deleted: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "other.txt")); err != nil {
		t.Fatal(err)
	}
}
