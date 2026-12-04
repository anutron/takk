package main

import (
	"context"
	"net/http"
	"os"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/config"
	"github.com/argus-foundry/takk/internal/mcp"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func init() {
	mounts = append(mounts, func(mux *http.ServeMux, service *board.Service) error {
		mux.Handle("/mcp", mcp.NewHandler(service))
		return nil
	})
}

func runMCP(ctx context.Context, cfg config.Config) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	secret, err := resolveToken(cfg, os.Getenv, cwd)
	if err != nil {
		return err
	}
	origin := "http://" + cfg.Address()
	if cfg.UsesDomain() || cfg.TLSCertFile != "" {
		origin = cfg.ReviewOrigin()
	}
	return mcp.Proxy(ctx, origin, secret, &sdk.StdioTransport{})
}
