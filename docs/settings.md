# Settings

Use the gear in Decide to open Settings. The local owner can change the board address, defaults for new boards, idle-session wake, the macOS login service, and server configuration. A server setting that needs a restart shows the command after you save it. The local login service setting reflects the launchd installation for the running data directory.

Under Appearance, select a theme to preview it, then choose Save changes. The selection applies to the board, Decide, Settings, and onboarding. Prism is the default. System uses Sparse in light mode and Prism in dark mode. Ink offers higher contrast and stronger focus rings.

Embedded hosts can set an initial theme with `embed.Options.Theme` and persist updates with `Server.SetTheme`. `Server.Theme` returns the effective selection. A saved value in the data directory's `config.toml` takes precedence over the startup option. Valid built-in IDs are `prism`, `sparse`, `bookish`, `springtime`, `ink`, `terminal`, `afterglow`, `brassworks`, and `system`. Use `custom-<file-stem>` for a TOML file under `themes/`. Embedded hosts can read those files and apply the selection to Decide. The authoring tools run on the standalone service.

## Embedded Settings page

Embedded hosts can mount the same Settings page by setting `embed.Options.SettingsPage`:

```go
server, err := embed.New(ctx, embed.Options{
	DataDir:  dir,
	Settings: embed.Settings{AllowOverride: true},
	SettingsPage: &embed.SettingsPage{
		Owner: "host-human", // the HumanID passed to Bootstrap
		Host:  hostSettings, // optional embed.HostSettings
	},
})
```

The server then serves `/settings`, `/settings/settings.js`, `/settings/settings.css`, `GET` and `PATCH /api/v1/settings`, and `DELETE /api/v1/settings/themes/{theme}`, and Decide shows the gear link. The page also loads `/decide/theme.js`, `/decide/themes.css`, `/decide/custom-themes.css`, `/decide/style.css` and `/decide/transport.js`. Every path is root-relative, so a reverse proxy that forwards these paths can serve the page. Only the owner's browser session can read or change settings, with the usual origin and CSRF checks.

The embedded page shows the theme, the owner's display name, default board mode, default board name, board overrides, item kinds and event retention. It stores them in `config.toml` in the host's data directory. Saved board defaults replace the matching `Options.Settings` values immediately and on every later start. A display name saved on the page also updates the owner immediately. While the page is enabled, `Bootstrap` keeps a saved name and ignores `BootstrapOptions.HumanName`, so a host can pass its own name on every start without overwriting the owner's choice. Until a name is saved, the host's name applies. The page does not show or accept the board address, login service, idle-session wake, namespace, listener, port or TLS settings.

A host can add its own fields with `embed.HostSettings`. `ReadSettings` returns `embed.HostSettingsView` with `[]embed.SettingField` and an optional `RestartMessage`. Every host key must start with `host.` (`embed.HostSettingPrefix`). Fields without a group appear under Host. On save, the board sends the changed host keys to `UpdateSettings` and then saves its own keys only if the host accepts them. Wrap a validation error with `embed.ErrInvalid` to show its message. The restart notice shows `RestartMessage` while any host field has `RestartPending` set.

## Add a setting

1. Add the typed field and TOML tag to `internal/config/config.go`, or use a virtual field for a setting stored outside TOML.
2. Add one definition to the registry in `internal/config/settings.go`. Give it a key, group, label, description, default value, and a pointer to the field. Use `choice` for enumerated values, `restart` for values read only at process startup, and the validator argument for single-field rules. Use an apply hook if a field also changes derived values.
3. If first-run setup should ask about the setting, attach its question, recommendation, and card-specific options with `withOnboarding`. Register the answer and the next step in the onboarding workflow.

The API schema and Settings controls are built from the registry. The default, validation, and persistence are shared with the server. For settings used after startup, connect the runtime consumer and test its behavior. Run `make build test vet` and `make e2e` after changes.
