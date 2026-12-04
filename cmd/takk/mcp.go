package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/anutron/takk/internal/board"
	"github.com/anutron/takk/internal/brand"
	"github.com/anutron/takk/internal/config"
	"github.com/anutron/takk/internal/mcp"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func init() {
	mounts = append(mounts, func(mux *http.ServeMux, service *board.Service) error {
		mux.Handle("/mcp", mcp.NewHandler(service))
		return nil
	})
}

func runMCP(ctx context.Context, cfg config.Config) error {
	env := brand.EnvPrefix() + "TOKEN"
	secret := os.Getenv(env)
	if secret == "" {
		return fmt.Errorf("%s must contain a board bearer token", env)
	}
	return mcp.Proxy(ctx, cfg.Address(), secret, &sdk.StdioTransport{})
}
