package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/argus-foundry/takk/internal/api"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/config"
)

// HostKeyPrefix starts every host-owned setting key.
const HostKeyPrefix = "host."

const hostGroup = "Host"

// HostSettings adds host-owned fields to an embedded Settings page.
type HostSettings interface {
	// ReadSettings returns the host's current fields. Every key must start
	// with HostKeyPrefix.
	ReadSettings(context.Context) (HostSettingsView, error)
	// UpdateSettings validates and applies changed host fields, keyed by
	// field key. Wrap validation errors with board.ErrInvalid to show their
	// message to the owner.
	UpdateSettings(context.Context, map[string]json.RawMessage) error
}

// HostSettingsView lists host fields. RestartMessage appears in the page's
// restart notice while any host field has RestartPending set.
type HostSettingsView struct {
	Fields         []config.SettingField
	RestartMessage string
}

type embeddedSettings struct {
	server  *Server
	startup board.Settings
	host    HostSettings
}

// MountSettings mounts the Settings page for an embedded server. Only owner
// can read or change settings. Saved board defaults replace the startup
// settings immediately and on later starts.
func MountSettings(s *Server, owner string, startup board.Settings, host HostSettings) error {
	if strings.TrimSpace(owner) == "" {
		return errors.New("settings page owner is required")
	}
	backend := &embeddedSettings{server: s, startup: startup, host: host}
	cfg, err := backend.current()
	if err != nil {
		return err
	}
	if err := s.service.SetSettings(config.EmbeddedSettings(cfg, startup)); err != nil {
		return err
	}
	api.MountSettings(s.mux, s.service, owner, backend, s.theme)
	return nil
}

func (e *embeddedSettings) current() (config.Config, error) {
	return config.EmbeddedConfig(e.server.theme.Store.DataDir, e.server.theme.Path, e.startup, e.server.theme)
}

func (e *embeddedSettings) Read(ctx context.Context) (api.SettingsView, error) {
	cfg, err := e.current()
	if err != nil {
		return api.SettingsView{}, err
	}
	return e.view(ctx, cfg)
}

func (e *embeddedSettings) view(ctx context.Context, cfg config.Config) (api.SettingsView, error) {
	view := api.SettingsView{Fields: config.EmbeddedFields(cfg)}
	if e.host == nil {
		return view, nil
	}
	host, err := e.hostView(ctx)
	if err != nil {
		return api.SettingsView{}, err
	}
	for _, field := range host.Fields {
		if field.RestartPending {
			view.RestartMessage = host.RestartMessage
		}
	}
	view.Fields = append(view.Fields, host.Fields...)
	return view, nil
}

func (e *embeddedSettings) hostView(ctx context.Context) (HostSettingsView, error) {
	host, err := e.host.ReadSettings(ctx)
	if err != nil {
		return HostSettingsView{}, err
	}
	for i, field := range host.Fields {
		if !strings.HasPrefix(field.Key, HostKeyPrefix) {
			return HostSettingsView{}, fmt.Errorf("host setting %q must start with %q", field.Key, HostKeyPrefix)
		}
		if field.Group == "" {
			host.Fields[i].Group = hostGroup
		}
	}
	return host, nil
}

func (e *embeddedSettings) Update(ctx context.Context, updates map[string]json.RawMessage) (api.SettingsView, error) {
	e.server.mu.Lock()
	defer e.server.mu.Unlock()
	current, err := e.current()
	if err != nil {
		return api.SettingsView{}, err
	}
	own := make(map[string]json.RawMessage)
	hosted := make(map[string]json.RawMessage)
	for key, value := range updates {
		switch {
		case strings.HasPrefix(key, HostKeyPrefix) && e.host != nil:
			hosted[key] = value
		case config.EmbeddedSetting(key):
			own[key] = value
		default:
			return api.SettingsView{}, fmt.Errorf("%w: unknown setting", board.ErrInvalid)
		}
	}
	next, changes, err := config.ChangeSettings(current, own)
	if err != nil {
		return api.SettingsView{}, err
	}
	settings := config.EmbeddedSettings(next, e.startup)
	if err := settings.Validate(); err != nil {
		return api.SettingsView{}, err
	}
	if len(hosted) != 0 {
		if err := e.checkHostKeys(ctx, hosted); err != nil {
			return api.SettingsView{}, err
		}
		if err := e.host.UpdateSettings(ctx, hosted); err != nil {
			return api.SettingsView{}, err
		}
	}
	if err := config.SaveSettings(e.server.theme.Path, changes); err != nil {
		return api.SettingsView{}, err
	}
	if err := e.server.service.SetSettings(settings); err != nil {
		return api.SettingsView{}, err
	}
	return e.view(ctx, next)
}

func (e *embeddedSettings) checkHostKeys(ctx context.Context, updates map[string]json.RawMessage) error {
	host, err := e.hostView(ctx)
	if err != nil {
		return err
	}
	fields := make(map[string]config.SettingField, len(host.Fields))
	for _, field := range host.Fields {
		fields[field.Key] = field
	}
	for key := range updates {
		field, ok := fields[key]
		switch {
		case !ok:
			return fmt.Errorf("%w: unknown setting", board.ErrInvalid)
		case field.Unavailable != "":
			return fmt.Errorf("%w: %s: %s", board.ErrInvalid, field.Label, field.Unavailable)
		}
	}
	return nil
}
