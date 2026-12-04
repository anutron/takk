package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/argus-foundry/takk/internal/brand"
)

func TestLaunchAgentPlist(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	binary := filepath.Join(home, "checkout & <source>", "bin", brand.Name)
	data := filepath.Join(home, "data & notes")
	settings := filepath.Join(home, "user's config.toml")
	env := map[string]string{brand.EnvPrefix() + "CONFIG": settings}
	agent := NewAgent(home, 501, func(context.Context, ...string) ([]byte, error) {
		t.Fatal("writing a plist must not call launchctl")
		return nil, nil
	})
	if err := agent.Write(binary, data, env); err != nil {
		t.Fatal(err)
	}
	if gotDir, gotBinary, err := agent.Installation(); err != nil || gotDir != data || gotBinary != binary {
		t.Fatalf("installed data directory = %q, binary = %q, error = %v", gotDir, gotBinary, err)
	}
	path := filepath.Join(home, "Library", "LaunchAgents", "io.argus-foundry."+brand.Name+".plist")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, snippet := range []string{
		"<key>RunAtLoad</key>\n    <true", "<key>KeepAlive</key>\n    <true",
		"<string>serve</string>", "checkout &amp; &lt;source&gt;", "user&#39;s config.toml",
		"data &amp; notes/server.log",
	} {
		if !strings.Contains(string(raw), snippet) {
			t.Errorf("plist missing %q:\n%s", snippet, raw)
		}
	}
	if err := agent.Write(binary, filepath.Join(home, "other"), nil); err == nil {
		t.Fatal("overwrote an existing agent")
	}
	if err := agent.Remove(); err != nil {
		t.Fatal(err)
	}
	if err := agent.Remove(); err != nil {
		t.Fatal(err)
	}
}

func TestLaunchctlLifecycle(t *testing.T) {
	for _, domain := range []string{"gui/501", "user/501"} {
		t.Run(domain, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			var calls [][]string
			var loaded string
			agent := NewAgent(home, 501, func(_ context.Context, args ...string) ([]byte, error) {
				calls = append(calls, args)
				switch args[0] {
				case "print":
					if args[1] != loaded {
						return []byte("Could not find service"), errors.New("exit status 113")
					}
				case "bootstrap":
					if args[1] != domain {
						return []byte("Could not find domain"), errors.New("exit status 125")
					}
					loaded = domain + "/" + Label()
				case "bootout":
					loaded = ""
				}
				return nil, nil
			})
			ctx := t.Context()
			if err := agent.Start(ctx); err != nil {
				t.Fatal(err)
			}
			if err := agent.Start(ctx); err != nil {
				t.Fatal(err)
			}
			if err := agent.Stop(ctx); err != nil {
				t.Fatal(err)
			}
			if err := agent.Stop(ctx); err != nil {
				t.Fatal(err)
			}
			var actions [][]string
			for _, call := range calls {
				if call[0] != "print" {
					actions = append(actions, call)
				}
			}
			want := [][]string{{"bootstrap", "gui/501", agent.Path}}
			if domain == "user/501" {
				want = append(want, []string{"bootstrap", domain, agent.Path})
			}
			target := domain + "/" + Label()
			want = append(want, []string{"kickstart", target}, []string{"bootout", target})
			if !reflect.DeepEqual(actions, want) {
				t.Fatalf("launchctl actions = %v, want %v", actions, want)
			}
		})
	}
}

func TestLaunchctlLookupFailureIsNotAnUnloadedJob(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	agent := NewAgent(home, 501, func(_ context.Context, args ...string) ([]byte, error) {
		if args[0] != "print" {
			t.Fatalf("unexpected launchctl action %v", args)
		}
		return []byte("Operation not permitted"), errors.New("exit status 1")
	})
	if err := agent.Start(t.Context()); err == nil {
		t.Fatal("ignored the launchctl lookup error")
	}
}
