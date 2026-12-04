# Easy quickstart specification

## Purpose

Define how a local operator provisions the board service, reviews example items and discovers client setup from one command.
## Requirements
### Requirement: One-command local setup

The source checkout SHALL provide `./quickstart.sh` to check for Go, build the branded binary and run local initialization. It SHALL preserve existing preferences and reuse valid checkout and local human credentials. Durable credentials SHALL stay private at mode 0600 and SHALL never appear in output.

#### Scenario: Run setup again

- **WHEN** the operator repeats quickstart for the same checkout and data directory
- **THEN** the service and credentials are reused and a fresh review URL is available.

### Requirement: Detached local service

Quickstart SHALL start a user-owned detached service on 127.0.0.1, record its PID and log in the data directory and wait for health. The CLI SHALL provide status and a graceful stop scoped to the local service for that directory.

#### Scenario: Stop after the setup command exits

- **WHEN** the operator runs stop against the data directory after quickstart exits
- **THEN** the managed service stops and the existing data remains available for the next start.

#### Scenario: Another service occupies the port

- **WHEN** an unrelated service answers on the requested port
- **THEN** quickstart reports the conflict without adopting that process.

### Requirement: Optional demo and browser

Quickstart SHALL offer a dedicated demo board by default with one explanatory decision, FYI, action and todo. The decision SHALL have options and a recommendation. The demo SHALL be removable through `demo --reset`. Quickstart SHALL open `/decide` with a fresh ticket or print the URL if disabled or unavailable.

#### Scenario: Headless non-interactive setup

- **WHEN** setup runs with no terminal, or with `--yes --no-browser`
- **THEN** setup takes the defaults without prompting and prints a one-use review URL.

#### Scenario: Opt out of the demo

- **WHEN** the operator uses `--no-demo`
- **THEN** setup skips demo creation and opens or prints review for their project board.

### Requirement: Client and preference guidance

Quickstart SHALL offer persistent user-scope installation from the GitHub marketplace. It SHALL show the exact install command before requesting consent, default to declining, and skip installation when Claude Code is unavailable or the plugin is already installed. It SHALL provide a one-session launch command when Claude Code is available, and an uninstall command for the user-scope installation. Quickstart SHALL provide the Codex docs path, preference file and settings, start and stop commands, and log path.

#### Scenario: Respond to the Claude plugin offer

- **WHEN** Claude Code is available, the plugin is absent and the operator accepts the displayed command or passes `--install-plugin`
- **THEN** quickstart runs the displayed install command and prints the launch and uninstall guidance

#### Scenario: Accept defaults with Claude available

- **WHEN** the operator runs `--yes` with Claude Code on PATH
- **THEN** quickstart skips installation unless `--install-plugin` is also given

#### Scenario: Quickstart runs with an installed plugin

- **WHEN** the plugin is already installed
- **THEN** quickstart skips the installation and offers launch guidance

#### Scenario: Claude Code is missing

- **WHEN** the Claude Code CLI is absent
- **THEN** quickstart explains that the installation was skipped and completes the board setup
