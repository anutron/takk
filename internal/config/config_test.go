package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	prefix := brand.EnvPrefix()
	t.Setenv(prefix+"DATA_DIR", dir)
	t.Setenv(prefix+"CONFIG", "")
	t.Setenv(prefix+"LISTEN_ADDRESS", "")
	t.Setenv(prefix+"PORT", "")
	cfg, err := Load()
	if err != nil || cfg.Listen != "127.0.0.1" || cfg.Board.Mode != board.ProjectMode || len(cfg.Kinds) != 4 {
		t.Fatalf("defaults: %+v, %v", cfg, err)
	}
	path := filepath.Join(dir, "other.toml")
	if err := os.WriteFile(path, []byte("port = 8080\nkinds = [\"todo\", \"custom/work\"]\ntrusted_origins = [\"http://100.64.1.2:7743\", \"https://host.ts.net:7743\"]\ntrust_forwarded_headers = true\n[board]\nmode = \"named\"\nname = \"shared\"\nallow_override = false\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(prefix+"CONFIG", path)
	t.Setenv(prefix+"PORT", "8081")
	cfg, err = Load()
	if err != nil || cfg.Address() != "127.0.0.1:8081" || cfg.Board.Name != "shared" || cfg.Board.AllowOverride || len(cfg.Kinds) != 2 {
		t.Fatalf("overrides: %+v, %v", cfg, err)
	}
	if want := []string{"http://100.64.1.2:7743", "https://host.ts.net:7743"}; !slices.Equal(cfg.Settings().TrustedOrigins, want) {
		t.Fatalf("trusted origins: %v", cfg.Settings().TrustedOrigins)
	}
	if !cfg.Settings().TrustForwardedHeaders {
		t.Fatal("forwarding opt-in did not reach board settings")
	}
	t.Setenv(prefix+"LISTEN_ADDRESS", "0.0.0.0")
	if _, err := Load(); err == nil {
		t.Fatal("accepted off-loopback address without TLS")
	}
	cfg.Listen = "0.0.0.0"
	cfg.TLSCertFile = "/cert.pem"
	if err := cfg.ValidateListener(); err == nil {
		t.Fatal("accepted TLS certificate without a key")
	}
	cfg.TLSKeyFile = "/key.pem"
	if err := cfg.ValidateListener(); err != nil {
		t.Fatalf("off-loopback address with TLS: %v", err)
	}
}
