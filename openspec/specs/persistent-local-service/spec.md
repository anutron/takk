# persistent-local-service Specification

## Purpose
TBD - created by archiving change persistent-local-service. Update Purpose after archive.
## Requirements
### Requirement: Optional login service

The checkout quickstart SHALL offer to install a per-user macOS LaunchAgent after provisioning the board when attached to a terminal. The offer SHALL default to declining. The `--yes` and `--no` flags and unattended quickstart SHALL suppress the prompt and preserve detached operation when no service is installed. The CLI SHALL offer explicit service installation. The LaunchAgent SHALL use the absolute binary path, run the server at load, keep it running and store its logs in the selected data directory.

#### Scenario: Accept the service offer

- **WHEN** an operator accepts the service offer after the detached server starts
- **THEN** the service takes over the same data directory and the detached server exits without leaving a competing instance.

#### Scenario: Use defaults or decline

- **WHEN** the operator declines, presses Enter, runs without a terminal, or passes `--yes` or `--no`
- **THEN** an unregistered server stays detached.

### Requirement: Start, stop and status

The checkout start and stop scripts SHALL use the CLI lifecycle. Start SHALL start or reuse the installed LaunchAgent when present, otherwise use the detached lifecycle, and print the healthy server URL. Stop SHALL unload the loaded job while leaving its plist installed, or stop the detached server. Start and stop SHALL be idempotent. CLI status SHALL report whether a running server is managed by launchd.

#### Scenario: Restart an installed service

- **WHEN** the operator stops an installed service and later runs start or quickstart
- **THEN** the stored LaunchAgent starts again and the detached lifecycle does not spawn a second server.

#### Scenario: Use the scripts without macOS

- **WHEN** the operator uses explicit launchd service commands on another platform
- **THEN** the CLI explains that launchd is macOS-only.
- **WHEN** the operator uses the checkout lifecycle scripts on that platform
- **THEN** they use the detached lifecycle.

### Requirement: Remove a checkout installation

The uninstall script SHALL stop the server, remove its LaunchAgent and remove the checkout binary and user-scoped Claude plugin installed by quickstart. Uninstall SHALL preserve existing data and configuration by default, and require affirmative confirmation before removing quickstart data. Uninstall SHALL be safe to repeat.

#### Scenario: Keep data when uninstalling

- **WHEN** the operator runs uninstall and does not confirm data removal
- **THEN** the server is stopped and quickstart-installed components are removed while data and configuration are preserved.

#### Scenario: Preserve an existing Claude plugin

- **WHEN** Claude Code already had the plugin before quickstart
- **THEN** checkout uninstall leaves the existing plugin installed.
