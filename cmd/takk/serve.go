package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/anutron/takk/internal/board"
	"github.com/anutron/takk/internal/config"
)

// Adapter files register their routes here. The process owns one listener and
// one service. Adapters can register independently before main runs.
var mounts []func(*http.ServeMux, *board.Service) error

func runServer(ctx context.Context, cfg config.Config, service *board.Service) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	})
	for _, mount := range mounts {
		if err := mount(mux, service); err != nil {
			return err
		}
	}
	if cfg.Listen != "127.0.0.1" {
		return errors.New("listen address must be 127.0.0.1")
	}
	listener, err := net.Listen("tcp4", cfg.Address())
	if err != nil {
		return err
	}
	defer listener.Close()
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx }}
	result := make(chan error, 1)
	go func() { result <- server.Serve(listener) }()
	fmt.Printf("Listening on http://%s\n", listener.Addr())
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		err := <-result
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
