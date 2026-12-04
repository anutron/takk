## MODIFIED Requirements

### Requirement: Start, stop and status

The checkout start and stop scripts SHALL use the CLI lifecycle. Start SHALL start or reuse the installed LaunchAgent when present, otherwise use the detached lifecycle. Stop SHALL unload the loaded job while leaving its plist installed, or stop the detached server. Start and stop SHALL be idempotent. CLI status SHALL report whether a running server is managed by launchd. Start and running status SHALL print the browser review origin and a recovery command that works without adding the checkout executable to PATH.

#### Scenario: Restart an installed service

- **WHEN** the operator stops an installed service and later runs start or quickstart
- **THEN** the stored LaunchAgent starts again and the detached lifecycle does not spawn a second server.

#### Scenario: Reopen the local board

- **WHEN** the operator checks the running status or restarts the server
- **THEN** the printed address uses the same browser origin as quickstart for that installation and the operator can print a fresh one-use link from any project.

#### Scenario: Use the scripts without macOS

- **WHEN** the operator uses explicit launchd service commands on another platform
- **THEN** the CLI explains that launchd is macOS-only.
- **WHEN** the operator uses the checkout lifecycle scripts on that platform
- **THEN** they use the detached lifecycle.
