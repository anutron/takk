package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/argus-foundry/takk/internal/api"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/config"
)

// Adapter files register their routes here. The process owns one listener and
// one service. Adapters can register independently before main runs.
var mounts []func(*http.ServeMux, *board.Service) error

func runServer(ctx context.Context, cfg config.Config, service *board.Service) error {
	return runServerWithSetup(ctx, cfg, service, localSetupEnvironment())
}

func runServerWithSetup(ctx context.Context, cfg config.Config, service *board.Service, setup setupEnvironment) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	managed := cfg.Listen == "127.0.0.1"
	if managed {
		lock, err := lockFile(ctx, filepath.Join(cfg.DataDir, "serve.lock"), false)
		if err != nil {
			return err
		}
		if lock == nil {
			return errors.New("a local server already owns this data directory")
		}
		defer lock.Close()
	}
	var instance string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if instance != "" {
			w.Header().Set(instanceHeader, instance)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	for _, mount := range mounts {
		if err := mount(mux, service); err != nil {
			return err
		}
	}
	settings := newServerSettings(cfg, service, setup)
	api.MountSettings(mux, service, localReviewer.ID, settings)
	if err := cfg.ValidateListener(); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", cfg.Address())
	if err != nil {
		return err
	}
	defer listener.Close()
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx }}
	result := make(chan error, 1)
	scheme := "http"
	if cfg.TLSCertFile != "" {
		scheme = "https"
	}
	origin := fmt.Sprintf("%s://%s", scheme, listener.Addr())
	if managed {
		record, err := registerServer(cfg, origin)
		if err != nil {
			return err
		}
		defer os.Remove(filepath.Join(cfg.DataDir, serverPIDFile))
		record.install(mux, stop)
		instance = record.instance()
		api.MountDomainHandoff(mux, service, func(ctx context.Context) bool {
			current, err := config.LoadFor(cfg.DataDir)
			return err == nil && current.UsesDomain() && setupDomainHealthy(ctx, setup.client, current.ReviewOrigin(), instance)
		})
		done := make(chan struct{})
		go func() {
			defer close(done)
			watchOnboarding(ctx, settings, instance)
		}()
		defer func() { stop(); <-done }()
	}
	if cfg.TLSCertFile != "" {
		go func() { result <- server.ServeTLS(listener, cfg.TLSCertFile, cfg.TLSKeyFile) }()
	} else {
		go func() { result <- server.Serve(listener) }()
	}
	fmt.Printf("Listening on %s\n", origin)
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
