## Why

Embedded hosts such as Argus serve Decide but cannot show the board's own Settings page, because only the standalone CLI mounts it. The owner then has no place to change the board's theme or board defaults when the board runs inside another app. The board should own and store these settings in its own data directory, as it does when it runs on its own, while the host keeps its listener and its own app settings.

## What changes

- Add an opt-in `embed.Options.SettingsPage` that mounts `/settings`, its assets and the settings API on the embedded handler, so Decide shows its gear link.
- Back the page with the board's own `config.toml` in the host's data directory. Show only the settings that apply when embedded: theme and the live board defaults (mode, name, overrides, kinds and event retention).
- Hide standalone-only settings, such as the listener, port, TLS, login service, domain, idle-session wake and namespace.
- Let a host optionally add a few host-owned fields, with keys prefixed `host.`, through a host-supplied backend that the board calls for reads and writes.
- Apply saved board defaults over the host's startup defaults when the page is enabled.

## Capabilities

### New capabilities

### Modified capabilities

- `web-settings` lets embedded hosts mount the board's Settings page with embedded-only fields and optional host fields.
- `embedded-board-service` shows the Decide settings link when the host enables the Settings page.

## Impact

The changes affect the `embed` package, the server wiring, the settings page script and tests. Existing hosts see no change unless they set the new option.
