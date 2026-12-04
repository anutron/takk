package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
)

type Config struct {
	DataDir        string    `toml:"-"`
	Listen         string    `toml:"listen_address"`
	Port           int       `toml:"port"`
	Board          Ownership `toml:"board"`
	Kinds          []string  `toml:"kinds"`
	EventRetention int       `toml:"event_retention"`
	TLSCertFile    string    `toml:"tls_cert_file"`
	TLSKeyFile     string    `toml:"tls_key_file"`
	Setup          Setup     `toml:"setup"`
}

type Setup struct {
	Address      string `toml:"address"`
	DomainOrigin string `toml:"domain_origin"`
	Wake         bool   `toml:"wake"`
}

type Ownership struct {
	Mode          board.OwnershipMode `toml:"mode"`
	Namespace     string              `toml:"namespace"`
	Name          string              `toml:"name"`
	AllowOverride bool                `toml:"allow_override"`
}

func Load() (Config, error) {
	return LoadFor("")
}

func DataDir(dir string) (string, error) {
	prefix := brand.EnvPrefix()
	if dir == "" {
		dir = os.Getenv(prefix + "DATA_DIR")
	}
	if dir != "" {
		return filepath.Abs(dir)
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, brand.Name), nil
}

func LoadFor(dir string) (Config, error) {
	prefix := brand.EnvPrefix()
	dir, err := DataDir(dir)
	if err != nil {
		return Config{}, err
	}
	path := (Config{DataDir: dir}).ConfigPath()
	required := os.Getenv(prefix+"CONFIG") != ""
	cfg := Defaults(dir)
	meta, err := toml.DecodeFile(path, &cfg)
	if err != nil && (required || !errors.Is(err, os.ErrNotExist)) {
		// TOML parser diagnostics can include arbitrary configuration text.
		return Config{}, fmt.Errorf("could not read configuration from %q", path)
	}
	if len(meta.Undecoded()) != 0 {
		keys := make([]string, 0, len(meta.Undecoded()))
		for _, key := range meta.Undecoded() {
			keys = append(keys, key.String())
		}
		return Config{}, fmt.Errorf("unknown configuration keys: %s", strings.Join(keys, ", "))
	}
	if address := os.Getenv(prefix + "LISTEN_ADDRESS"); address != "" {
		cfg.Listen = address
	}
	if port := os.Getenv(prefix + "PORT"); port != "" {
		cfg.Port, err = strconv.Atoi(port)
		if err != nil {
			return Config{}, errors.New("invalid port override")
		}
	}
	if err := cfg.ValidateListener(); err != nil {
		return Config{}, err
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return Config{}, errors.New("port must be between 1 and 65535")
	}
	if err := cfg.Settings().Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Defaults(dir string) Config {
	return Config{
		DataDir: dir, Listen: "127.0.0.1", Port: 7337,
		Board:          Ownership{Mode: board.ProjectMode, Namespace: "default", AllowOverride: true},
		Kinds:          []string{"decision", "fyi", "action", "todo"},
		EventRetention: 10000,
		Setup:          Setup{Address: "localhost", Wake: true},
	}
}

func (c Config) ValidateListener() error {
	if net.ParseIP(c.Listen) == nil {
		return errors.New("listen address must be an IP address")
	}
	if (c.TLSCertFile == "") != (c.TLSKeyFile == "") {
		return errors.New("configure both tls_cert_file and tls_key_file")
	}
	if c.Listen != "127.0.0.1" && c.TLSCertFile == "" {
		return errors.New("a listener other than 127.0.0.1 requires TLS")
	}
	return nil
}

func (c Config) Address() string      { return net.JoinHostPort(c.Listen, strconv.Itoa(c.Port)) }
func (c Config) DatabasePath() string { return filepath.Join(c.DataDir, "board.sqlite") }
func (c Config) ConfigPath() string {
	if path := os.Getenv(brand.EnvPrefix() + "CONFIG"); path != "" {
		return path
	}
	return filepath.Join(c.DataDir, "config.toml")
}

func (c Config) LocalURL() string {
	if c.TLSCertFile != "" {
		return "https://" + c.Address()
	}
	return "http://" + net.JoinHostPort(brand.LocalHost(), strconv.Itoa(c.Port))
}

func (c Config) ReviewOrigin() string {
	if c.UsesDomain() {
		return "https://" + brand.DomainHost
	}
	return c.LocalURL()
}

func (c Config) UsesDomain() bool {
	return c.Setup.Address == "domain" && c.Setup.DomainOrigin == "https://"+brand.DomainHost
}
func (c Config) Settings() board.Settings {
	return board.Settings{Mode: c.Board.Mode, Namespace: c.Board.Namespace, Name: c.Board.Name,
		AllowOverride: c.Board.AllowOverride, EnabledKinds: c.Kinds, EventRetention: c.EventRetention}
}
