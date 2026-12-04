package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/argus-foundry/takk/internal/api"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
)

type serverSettings struct {
	mu          sync.Mutex
	running     config.Config
	configPath  string
	overrides   map[string]string
	service     *board.Service
	env         setupEnvironment
	serviceDone <-chan error
	serviceErr  error
}

func newServerSettings(cfg config.Config, service *board.Service, env setupEnvironment) *serverSettings {
	path := cfg.ConfigPath()
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	s := &serverSettings{running: cfg, configPath: path, service: service, env: env, overrides: make(map[string]string)}
	for key, envName := range map[string]string{"port": "PORT", "listen_address": "LISTEN_ADDRESS"} {
		name := brand.EnvPrefix() + envName
		if os.Getenv(name) != "" {
			s.overrides[key] = name
		}
	}
	return s
}

func (s *serverSettings) Read(_ context.Context) (api.SettingsView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, serviceUnavailable, err := s.read()
	if err != nil {
		return api.SettingsView{}, err
	}
	return s.view(cfg, serviceUnavailable), nil
}

func (s *serverSettings) read() (config.Config, string, error) {
	cfg, err := config.LoadSaved(s.running.DataDir, s.configPath)
	if err != nil {
		return cfg, "", err
	}
	if s.serviceDone != nil {
		select {
		case s.serviceErr = <-s.serviceDone:
			s.serviceDone = nil
		default:
		}
	}
	switch {
	case s.running.Listen != "127.0.0.1":
		return cfg, "The login service requires a localhost listener.", nil
	case s.env.serviceState == nil || s.env.changeService == nil:
		return cfg, "The macOS login service is unavailable.", nil
	}
	installed, available, err := s.env.serviceState(cfg)
	cfg.KeepRunning = installed
	switch {
	case err != nil:
		return cfg, "Could not read the macOS login service.", nil
	case !available:
		return cfg, "A login service already uses another data directory.", nil
	case s.serviceDone != nil:
		return cfg, "The login service is changing.", nil
	default:
		return cfg, "", nil
	}
}

func (s *serverSettings) view(cfg config.Config, serviceUnavailable string) api.SettingsView {
	out := api.SettingsView{
		Fields: config.SettingFields(cfg, s.running), DomainPending: cfg.Setup.Address == "domain" && !cfg.UsesDomain(),
		ServiceTransition: s.serviceDone != nil,
	}
	if cfg.UsesDomain() {
		out.DomainOrigin = cfg.ReviewOrigin()
	}
	if s.serviceErr != nil {
		out.ServiceError = "Could not change the login service. See server.log for details."
	}
	for i, field := range out.Fields {
		switch {
		case s.overrides[field.Key] != "":
			out.Fields[i].Unavailable = "Controlled by " + s.overrides[field.Key] + "."
			out.Fields[i].RestartPending = false
		case field.Key == "keep_running":
			out.Fields[i].Unavailable = serviceUnavailable
		case field.Key == "setup.address" && s.running.Listen != "127.0.0.1":
			out.Fields[i].Unavailable = "The puma-dev domain requires a localhost listener."
		case field.RestartPending:
			out.RestartCommand, out.RestartMessage = s.restart(cfg)
		}
	}
	return out
}

func (s *serverSettings) Update(ctx context.Context, updates map[string]json.RawMessage) (api.SettingsView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, serviceUnavailable, err := s.read()
	if err != nil {
		return api.SettingsView{}, err
	}
	for _, field := range s.view(current, serviceUnavailable).Fields {
		if _, changing := updates[field.Key]; changing && field.Unavailable != "" {
			return api.SettingsView{}, fmt.Errorf("%w: %s: %s", board.ErrInvalid, field.Label, field.Unavailable)
		}
	}
	next, changes, err := config.ChangeSettings(current, updates)
	if err != nil {
		return api.SettingsView{}, err
	}
	if next.KeepRunning && next.Listen != "127.0.0.1" {
		return api.SettingsView{}, fmt.Errorf("%w: disable the login service before changing to a non-local listener", board.ErrInvalid)
	}
	if next.KeepRunning != current.KeepRunning && s.view(next, serviceUnavailable).RestartCommand != "" {
		return api.SettingsView{}, fmt.Errorf("%w: restart to apply server settings before changing the login service", board.ErrInvalid)
	}
	if changes["tls_cert_file"] != nil || changes["tls_key_file"] != nil {
		if next.TLSCertFile != "" {
			if _, err := tls.LoadX509KeyPair(next.TLSCertFile, next.TLSKeyFile); err != nil {
				return api.SettingsView{}, fmt.Errorf("%w: could not load the TLS certificate and key", board.ErrInvalid)
			}
		}
	}
	var domain *bool
	if next.Setup.Address != current.Setup.Address {
		enable := next.Setup.Address == "domain"
		domain = &enable
	}
	kinds, _ := changes["kinds"].([]string)
	save := func() error { return config.SaveSettings(s.configPath, changes) }
	if domain != nil || kinds != nil {
		err = s.service.ApplySetupSettings(ctx, domain, kinds, save)
		if errors.Is(err, board.ErrNotFound) {
			err = fmt.Errorf("%w: open the Getting started board with %s quickstart before changing the board address", board.ErrInvalid, brand.Name)
		}
	} else {
		err = save()
	}
	if err != nil {
		return api.SettingsView{}, err
	}
	live := config.LiveSettings(s.running, next)
	if err := s.service.SetSettings(live.Settings()); err != nil {
		return api.SettingsView{}, err
	}
	s.running = live
	if next.KeepRunning != current.KeepRunning {
		s.serviceDone, s.serviceErr = s.env.changeService(next, next.KeepRunning)
		next.KeepRunning = current.KeepRunning
		if s.serviceErr != nil {
			return s.view(next, ""), nil
		}
		serviceUnavailable = "The login service is changing."
	}
	return s.view(next, serviceUnavailable), nil
}

func (s *serverSettings) restart(next config.Config) (command, message string) {
	binary, err := os.Executable()
	if err != nil {
		binary = brand.Name
	}
	executable := shellQuote(binary)
	dir := " --data-dir " + shellQuote(s.running.DataDir)
	prefix := brand.EnvPrefix()
	configEnv := prefix + "CONFIG=" + shellQuote(s.configPath) + " "
	for _, key := range []string{"listen_address", "port"} {
		if name := s.overrides[key]; name != "" {
			configEnv += name + "=" + shellQuote(os.Getenv(name)) + " "
		}
	}
	if s.running.Listen == "127.0.0.1" && next.Listen == "127.0.0.1" {
		return executable + " stop" + dir + " && " + configEnv + executable + " start" + dir, "Run this in Terminal to apply the saved settings."
	}
	serve := configEnv + prefix + "DATA_DIR=" + shellQuote(s.running.DataDir) + " " + executable + " serve"
	if s.running.Listen == "127.0.0.1" {
		return executable + " stop" + dir + " && " + serve, "Run this in Terminal to restart with the new listener."
	}
	return serve, "Stop the running server, then run this in Terminal."
}
