package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/store"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPCommand(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(dir, "board.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	service, err := board.New(db, board.Settings{})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	for _, mount := range mounts {
		if err := mount(mux, service); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(mux)
	defer server.Close()

	token, err := service.CreateToken(ctx, board.Principal{ID: "agent", Role: board.Agent,
		Project: "example", Session: "session", Grants: board.GrantRead | board.GrantPost}, time.Time{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	proxyDir := filepath.Join(dir, "proxy")
	prefix := brand.EnvPrefix()
	t.Setenv(prefix+"DATA_DIR", proxyDir)
	t.Setenv(prefix+"TOKEN", token.Secret)
	t.Setenv(prefix+"PORT", strconv.Itoa(server.Listener.Addr().(*net.TCPAddr).Port))
	t.Setenv(prefix+"LISTEN_ADDRESS", "127.0.0.1")
	t.Setenv(prefix+"CONFIG", "")
	t.Setenv("TEST_MCP_COMMAND", "1")
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMCPCommandProcess$")
	client := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil)
	session, err := client.Connect(ctx, &sdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "board_post", Arguments: map[string]any{
		"kind": "fyi", "subject": "Stdio", "body": "Sent by the MCP command.",
	}})
	if err != nil || result.IsError {
		t.Fatalf("stdio post: %v, %+v", err, result)
	}
	snapshot, err := service.List(ctx, board.Bearer(token.Secret), 0, board.ListFilter{})
	if err != nil || len(snapshot.Items) != 1 || snapshot.Items[0].Subject != "Stdio" {
		t.Fatalf("daemon snapshot: %v, %+v", err, snapshot)
	}
	if _, err := os.Stat(proxyDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("proxy touched its local data directory: %v", err)
	}
}

func TestMCPCommandProcess(t *testing.T) {
	if os.Getenv("TEST_MCP_COMMAND") != "1" {
		return
	}
	if err := run([]string{"mcp"}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}
