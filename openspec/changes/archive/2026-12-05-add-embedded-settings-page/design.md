## Context

`api.MountSettings` serves the Settings page and API for a `SettingsBackend`. Only `cmd/takk/serve.go` calls it, with a backend that edits the standalone `config.toml`, the login service and the listener. Decide adds its gear link only when `GET /settings` is registered on the same mux. Embedded servers already persist the theme in `<DataDir>/config.toml` through `config.ThemePreference`.

## Goals and non-goals

- Goal: an embedded host enables the board's Settings page with one option and the page works behind a reverse proxy with the existing human-session, origin and CSRF checks.
- Goal: the board stores its settings in its own data directory. The host does not mirror them.
- Goal: a host can add a few of its own fields without building a second page.
- Non-goal: editing the human display name. The host supplies it at every bootstrap, so a saved value would not persist.
- Non-goal: restart-only board settings such as the namespace, and listener, TLS, domain or login-service settings, which the host owns or which do not apply.

## Decisions

### Opt-in option on `embed.Options`

`Options.SettingsPage *SettingsPage` enables the page. `SettingsPage.Owner` is the human principal allowed to read and write settings, normally the `HumanID` passed to `Bootstrap`. `SettingsPage.Host` is an optional `HostSettings` backend. A nil option keeps today's behavior.

### Embedded field allowlist

The embedded backend reuses the shared registry and filters it to `theme`, `board.mode`, `board.name`, `board.allow_override`, `kinds` and `event_retention`. These all apply live through `Service.SetSettings`. Updates to any other registry key fail as an unknown setting.

### Startup values

When the page is enabled, the effective board defaults start from the host's `Options.Settings`, with the service defaults filled in. Any of the allowlisted keys saved in `config.toml` replace them. The namespace, trusted origins, forwarded headers and session board limit always come from the host. The theme keeps its current behavior: a saved value wins over `Options.Theme`.

### Host fields

`HostSettings` has `ReadSettings(ctx) (HostSettingsView, error)` and `UpdateSettings(ctx, map[string]json.RawMessage) error`. Every host key must start with `host.` so it cannot collide with board keys. A save sends host keys to the host first and saves board keys only if the host accepts. A host returns an error wrapping `embed.ErrInvalid` to show its message with HTTP 400. A host field may set `RequiresRestart` and `RestartPending`; the view's `RestartMessage` then appears in the page's restart notice without a command.

## Risks and trade-offs

- If the host accepts its keys but the board's file write then fails, the host change stays applied. The board validates its own keys before calling the host, so only an I/O failure can cause this.
- A user who saves board defaults overrides the host's startup defaults. This follows the rule that the board owns its settings.
