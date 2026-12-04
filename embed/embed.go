// Package embed hosts the board service inside a Go application.
package embed

import (
	"context"
	"log/slog"
	"path/filepath"
	"runtime/debug"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/config"
	"github.com/argus-foundry/takk/internal/server"
)

// Version defaults to the module version, or "dev" for a local build. Set
// github.com/argus-foundry/takk/embed.Version with the linker's -X flag to
// override it at build time.
var Version string

func init() {
	if Version != "" {
		return
	}
	Version = "dev"
	const module = "github.com/argus-foundry/takk"
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	if info.Main.Path == module {
		Version = moduleVersion(&info.Main)
		return
	}
	for _, dep := range info.Deps {
		if dep.Path == module {
			Version = moduleVersion(dep)
			return
		}
	}
}

func moduleVersion(module *debug.Module) string {
	if module.Replace != nil {
		module = module.Replace
	}
	if module.Version == "" || module.Version == "(devel)" {
		return "dev"
	}
	return module.Version
}

// VersionHeader identifies the build in GET /healthz responses.
const VersionHeader = server.VersionHeader

type (
	Server           = server.Server
	Settings         = board.Settings
	OwnershipMode    = board.OwnershipMode
	BootstrapOptions = board.BootstrapOptions
	BootstrapResult  = board.BootstrapResult
)

const (
	ProjectMode = board.ProjectMode
	SessionMode = board.SessionMode
	NamedMode   = board.NamedMode
)

// Options configures the embedded server. The host owns the HTTP listener.
type Options struct {
	DataDir      string
	Settings     Settings
	RedirectRoot bool
	Logger       *slog.Logger

	// TrustedOrigins lists HTTP(S) origins where a reverse proxy serves Decide.
	TrustedOrigins []string
	// TrustForwardedHeaders lets an explicitly trusted proxy supply its public origin.
	TrustForwardedHeaders bool
	// HumanSessionBoardLimit overrides the default of 256 boards per ticket.
	HumanSessionBoardLimit int
	// Theme is the initial web theme when the data directory has no saved
	// preference. An empty or unknown value defaults to Prism.
	Theme string
}

// New opens the data directory and constructs the HTTP handler. Its context
// applies to startup, and each request uses its own context.
func New(ctx context.Context, options Options) (*Server, error) {
	settings := options.Settings
	if options.TrustedOrigins != nil {
		settings.TrustedOrigins = options.TrustedOrigins
	}
	if options.TrustForwardedHeaders {
		settings.TrustForwardedHeaders = true
	}
	if options.HumanSessionBoardLimit != 0 {
		settings.HumanSessionBoardLimit = options.HumanSessionBoardLimit
	}
	theme := config.ThemePreference{Path: filepath.Join(options.DataDir, "config.toml"), Default: options.Theme}
	return server.New(ctx, options.DataDir, settings, options.RedirectRoot, Version, options.Logger, theme)
}
