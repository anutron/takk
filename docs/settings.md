# Settings

Use the gear in Decide to open Settings. The local owner can change the board address, defaults for new boards, idle-session wake, the macOS login service, and server configuration. A server setting that needs a restart shows the command after you save it. The local login service setting reflects the launchd installation for the running data directory.

## Add a setting

1. Add the typed field and TOML tag to `internal/config/config.go`, or use a virtual field for a setting stored outside TOML.
2. Add one definition to the registry in `internal/config/settings.go`. Give it a key, group, label, description, default value, and a pointer to the field. Use `choice` for enumerated values, `restart` for values read only at process startup, and the validator argument for single-field rules. Use an apply hook if a field also changes derived values.
3. If first-run setup should ask about the setting, attach its question, recommendation, and card-specific options with `withOnboarding`. Register the answer and the next step in the onboarding workflow.

The API schema and Settings controls are built from the registry. The default, validation, and persistence are shared with the server. For settings used after startup, connect the runtime consumer and test its behavior. Run `make build test vet` and `make e2e` after changes.
