## Why

Embedded hosts call bootstrap with the human's display name on every start, and bootstrap always writes it. A name the owner changes in the board's Settings page would be overwritten at the next restart, so the board would not own the name.

## What changes

- Add a display name field to the embedded Settings page. The board saves it in its own `config.toml` and applies it to the owner immediately.
- When the embedded Settings page is enabled and a name has been saved, bootstrap keeps the saved name and ignores the host's `HumanName`. Otherwise bootstrap behaves as before.

## Capabilities

### New capabilities

### Modified capabilities

- `web-settings` adds the display name to the embedded Settings page.
- `embedded-board-service` keeps a saved display name across bootstrap.

## Impact

The changes affect the embedded settings backend, the server's bootstrap wrapper, the board service and tests. Hosts that do not enable the Settings page see no change.
