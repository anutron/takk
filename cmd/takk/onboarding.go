package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
	"golang.org/x/sys/unix"
)

type setupEnvironment struct {
	home           func() (string, error)
	resolverDir    string
	findPuma       func() error
	client         *http.Client
	installService func(config.Config) error
}

func localSetupEnvironment() setupEnvironment {
	env := setupEnvironment{home: os.UserHomeDir, resolverDir: "/etc/resolver", client: localClient}
	agent, err := localAgent()
	if err == nil && agent != nil && os.Getenv(brand.EnvPrefix()+"LAUNCHD") != "1" {
		installed, _, err := agentInstallation(agent)
		if err == nil && installed == "" {
			env.installService = installServiceAfterAnswer
		}
	}
	return env
}

// The child owns the handoff so it can stop this server after the answer commits.
func installServiceAfterAnswer(cfg config.Config) error {
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	file, err := openPrivate(filepath.Join(cfg.DataDir, serverLogFile), unix.O_WRONLY|unix.O_CREAT|unix.O_APPEND)
	if err != nil {
		return err
	}
	defer file.Close()
	cmd := exec.Command(binary, "service", "install", "--data-dir", cfg.DataDir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdout, cmd.Stderr = file, file
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func watchOnboarding(ctx context.Context, service *board.Service, cfg config.Config, env setupEnvironment, instance string) {
	ticks := time.NewTicker(300 * time.Millisecond)
	defer ticks.Stop()
	var probeAfter time.Time
	var lastError string
	for {
		if err := advanceOnboarding(ctx, service, &cfg, env, instance, &probeAfter); err != nil && ctx.Err() == nil {
			if err.Error() != lastError {
				log.Printf("Board setup: %v", err)
				lastError = err.Error()
			}
		} else {
			lastError = ""
		}
		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
		}
	}
}

func advanceOnboarding(ctx context.Context, service *board.Service, cfg *config.Config, env setupEnvironment, instance string, probeAfter *time.Time) error {
	next := *cfg
	preferences := board.SetupPreferences{Address: cfg.Setup.Address, Mode: cfg.Board.Mode, Name: cfg.Board.Name,
		AllowOverride: cfg.Board.AllowOverride, Kinds: cfg.Kinds, Wake: cfg.Setup.Wake,
		LocalURL: cfg.LocalURL(), DomainURL: "https://" + brand.DomainHost, OfferService: env.installService != nil}
	installService := false
	pending, err := service.AdvanceOnboarding(ctx, preferences, func(p board.SetupPreferences) error {
		installService = p.KeepRunning
		if next.Setup.Address != p.Address {
			next.Setup.Address, next.Setup.DomainOrigin = p.Address, ""
		}
		next.Board.Mode, next.Board.Name, next.Board.AllowOverride = p.Mode, p.Name, p.AllowOverride
		next.Kinds, next.Setup.Wake = p.Kinds, p.Wake
		if err := saveSetupConfig(next); err != nil {
			return err
		}
		return service.SetSettings(next.Settings())
	})
	if err != nil {
		return err
	}
	*cfg = next
	if installService && env.installService != nil {
		if err := env.installService(next); err != nil {
			return fmt.Errorf("could not start login service installation: %w", err)
		}
	}
	if !pending {
		return nil
	}
	ready, err := service.ReconcileSetupDomain(ctx, func() error { return env.configurePuma(cfg.Port) }, env.pumaCommands)
	if err != nil {
		return err
	}
	if !ready || time.Now().Before(*probeAfter) {
		return nil
	}
	*probeAfter = time.Now().Add(3 * time.Second)
	if !setupDomainHealthy(ctx, env.client, preferences.DomainURL, instance) {
		return nil
	}
	next.Setup.DomainOrigin = preferences.DomainURL
	if err := service.ConfirmSetupDomain(ctx, preferences.DomainURL, func() error { return saveSetupConfig(next) }); err != nil {
		return err
	}
	*cfg = next
	return nil
}

func setupDomainHealthy(ctx context.Context, client *http.Client, origin, instance string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, origin+"/healthz", nil)
	if err != nil {
		return false
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusNoContent && res.Header.Get(instanceHeader) == instance
}

func saveSetupConfig(cfg config.Config) error {
	if err := cfg.Settings().Validate(); err != nil {
		return err
	}
	path := cfg.ConfigPath()
	saved := config.Defaults(cfg.DataDir)
	if _, err := toml.DecodeFile(path, &saved); err != nil {
		return fmt.Errorf("could not read preferences from %s", path)
	}
	saved.Board.Mode, saved.Board.Name, saved.Board.AllowOverride = cfg.Board.Mode, cfg.Board.Name, cfg.Board.AllowOverride
	saved.Kinds, saved.Setup = cfg.Kinds, cfg.Setup
	var encoded bytes.Buffer
	if err := toml.NewEncoder(&encoded).Encode(saved); err != nil {
		return err
	}
	dir, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return writePrivateFile(dir, filepath.Base(path), ".setup-"+strconv.Itoa(os.Getpid()), encoded.String())
}
