// Package server wires the board service to its HTTP transports.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"

	"github.com/argus-foundry/takk/internal/api"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/mcp"
	"github.com/argus-foundry/takk/internal/store"
)

const VersionHeader = "X-Board-Version"

// Server exposes the HTTP handler and owns the board database.
type Server struct {
	service *board.Service
	mux     *http.ServeMux
	logger  *slog.Logger
	closeDB func() error

	mu     sync.Mutex
	tokens map[string]string
}

func New(ctx context.Context, dataDir string, settings board.Settings, redirectRoot bool, version string, logger *slog.Logger) (*Server, error) {
	if logger == nil {
		logger = slog.Default()
	}
	service, closeDB, err := OpenBoardService(ctx, dataDir, settings)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	Mount(mux, service, redirectRoot)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set(VersionHeader, version)
		w.WriteHeader(http.StatusNoContent)
	})
	return &Server{service: service, mux: mux, logger: logger, closeDB: closeDB, tokens: make(map[string]string)}, nil
}

func OpenBoardService(ctx context.Context, dataDir string, settings board.Settings) (*board.Service, func() error, error) {
	if dataDir == "" {
		return nil, nil, errors.New("board data directory is required")
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, nil, err
	}
	db, err := store.Open(ctx, filepath.Join(dataDir, "board.sqlite"))
	if err != nil {
		return nil, nil, err
	}
	service, err := board.New(db, settings)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return service, db.Close, nil
}

func Mount(mux *http.ServeMux, service *board.Service, redirectRoot bool) {
	api.MountWithRootRedirect(mux, service, redirectRoot)
	mux.Handle("/mcp", mcp.NewHandler(service))
}

// Local exposes the process-local controls needed by the standalone CLI.
func Local(s *Server) (*http.ServeMux, *board.Service) { return s.mux, s.service }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if p := recover(); p != nil {
			if p != http.ErrAbortHandler {
				s.logger.ErrorContext(r.Context(), "board request panicked", "stack", string(debug.Stack()))
			}
			panic(http.ErrAbortHandler)
		}
	}()
	s.mux.ServeHTTP(w, r)
}

// Bootstrap registers the human and returns an unrestricted administrator
// token. Supply the saved token on restart. Calls on the same instance can
// omit the token after the first successful bootstrap for that administrator.
func (s *Server) Bootstrap(ctx context.Context, input board.BootstrapOptions) (board.BootstrapResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if input.AdministratorToken == "" {
		input.AdministratorToken = s.tokens[input.AdministratorID]
	}
	result, err := s.service.Bootstrap(ctx, input)
	if err == nil {
		s.tokens[input.AdministratorID] = result.AdministratorToken
	}
	return result, err
}

// Close releases the database. Shut down HTTP before calling Close.
func (s *Server) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	clear(s.tokens)
	return s.closeDB()
}
