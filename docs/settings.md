# Settings

Use the gear in Decide to open Settings. The local owner can change the board address, defaults for new boards, idle-session wake, the macOS login service, and server configuration. A server setting that needs a restart shows the command after you save it. The local login service setting reflects the launchd installation for the running data directory.

Under Appearance, select a theme to preview it, then choose Save changes. The selection applies to the board, Decide, Settings, and onboarding. Prism is the default. System uses Sparse in light mode and Prism in dark mode. Ink offers higher contrast and stronger focus rings.

Embedded hosts can set an initial theme with `embed.Options.Theme` and persist updates with `Server.SetTheme`. `Server.Theme` returns the effective selection. A saved value in the data directory's `config.toml` takes precedence over the startup option. Valid built-in IDs are `prism`, `sparse`, `bookish`, `springtime`, `ink`, `terminal`, `afterglow`, `brassworks`, and `system`. Use `custom-<file-stem>` for a TOML file under `themes/`. Embedded hosts can read those files and apply the selection to Decide. The authoring tools run on the standalone service.

## Add a setting

1. Add the typed field and TOML tag to `internal/config/config.go`, or use a virtual field for a setting stored outside TOML.
2. Add one definition to the registry in `internal/config/settings.go`. Give it a key, group, label, description, default value, and a pointer to the field. Use `choice` for enumerated values, `restart` for values read only at process startup, and the validator argument for single-field rules. Use an apply hook if a field also changes derived values.
3. If first-run setup should ask about the setting, attach its question, recommendation, and card-specific options with `withOnboarding`. Register the answer and the next step in the onboarding workflow.

The API schema and Settings controls are built from the registry. The default, validation, and persistence are shared with the server. For settings used after startup, connect the runtime consumer and test its behavior. Run `make build test vet` and `make e2e` after changes.
