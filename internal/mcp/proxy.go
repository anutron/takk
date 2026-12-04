package mcp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Proxy forwards stdio requests to a running local daemon. The daemon remains
// the source of tool schemas, authorization and persisted state.
func Proxy(ctx context.Context, address, secret string, transport sdk.Transport) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil || host != "127.0.0.1" {
		return errors.New("MCP daemon address must be on 127.0.0.1")
	}
	client := sdk.NewClient(&sdk.Implementation{Name: "stdio-proxy"}, nil)
	upstream, err := client.Connect(ctx, &sdk.StreamableClientTransport{
		Endpoint:             "http://" + address + "/mcp",
		DisableStandaloneSSE: true,
		HTTPClient: &http.Client{
			Transport:     bearerTransport{next: http.DefaultTransport, secret: secret},
			Timeout:       40 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil)
	if err != nil {
		return fmt.Errorf("connect to MCP daemon: %w", err)
	}
	defer upstream.Close()

	server := sdk.NewServer(upstream.InitializeResult().ServerInfo, nil)
	for tool, err := range upstream.Tools(ctx, nil) {
		if err != nil {
			return fmt.Errorf("discover MCP daemon tools: %w", err)
		}
		server.AddTool(tool, func(ctx context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			result, err := upstream.CallTool(ctx, &sdk.CallToolParams{Name: req.Params.Name, Arguments: req.Params.Arguments})
			if err != nil {
				result = &sdk.CallToolResult{}
				result.SetError(fmt.Errorf("call MCP daemon: %w", err))
			}
			return result, nil
		})
	}
	err = server.Run(ctx, transport)
	if errors.Is(err, context.Canceled) && ctx.Err() != nil {
		return nil
	}
	return err
}

type bearerTransport struct {
	next   http.RoundTripper
	secret string
}

func (t bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+t.secret)
	return t.next.RoundTrip(req)
}
