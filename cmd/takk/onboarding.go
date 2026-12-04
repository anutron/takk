package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
)

type setupEnvironment struct {
	home        func() (string, error)
	resolverDir string
	client      *http.Client
}

func localSetupEnvironment() setupEnvironment {
	return setupEnvironment{home: os.UserHomeDir, resolverDir: "/etc/resolver", client: localClient}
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
		LocalURL: cfg.LocalURL(), DomainURL: "https://" + brand.DomainHost}
	pending, err := service.AdvanceOnboarding(ctx, preferences, func(p board.SetupPreferences) error {
		if next.Setup.Address != p.Address {
			next.Setup.Address, next.Setup.DomainOrigin = p.Address, ""
		}
		next.Board.Mode, next.Board.Name, next.Board.AllowOverride = p.Mode, p.Name, p.AllowOverride
		next.Kinds, next.Setup.Wake = p.Kinds, p.Wake
		if err := saveSetupConfig(next); err != nil {
			return err
		}
		return service.SetSettings(next.Settings())
	}, func() (string, error) {
		return env.configurePuma(cfg.Port)
	})
	if err != nil {
		return err
	}
	*cfg = next
	if !pending || time.Now().Before(*probeAfter) {
		return nil
	}
	*probeAfter = time.Now().Add(3 * time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, preferences.DomainURL+"/healthz", nil)
	if err != nil {
		return err
	}
	res, err := env.client.Do(req)
	if err != nil {
		return nil // Health remains pending until the user has configured puma-dev.
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent || res.Header.Get(instanceHeader) != instance {
		return nil
	}
	next.Setup.DomainOrigin = preferences.DomainURL
	if err := service.ConfirmSetupDomain(ctx, func() error { return saveSetupConfig(next) }); err != nil {
		return err
	}
	*cfg = next
	return nil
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
