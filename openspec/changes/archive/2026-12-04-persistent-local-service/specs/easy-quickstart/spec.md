## MODIFIED Requirements

### Requirement: Detached local service

Quickstart SHALL start or reuse a user-owned server on 127.0.0.1, record its PID and log in the data directory and wait for health. Quickstart SHALL use detached operation when no LaunchAgent owns the selected server and SHALL start or reuse the launchd job when the selected server is registered as a service. The CLI SHALL provide status and graceful stop scoped to the local server for that data directory.

#### Scenario: Stop after the setup command exits

- **WHEN** the operator runs stop against the data directory after quickstart exits
- **THEN** the local server stops and the existing data remains available for the next start.

#### Scenario: Another service occupies the port

- **WHEN** an unrelated service answers on the requested port
- **THEN** quickstart reports the conflict without adopting that process.

### Requirement: Optional demo and browser

Quickstart SHALL create a dedicated demo board by default with one explanatory decision, FYI, action and todo. The decision SHALL have options and a recommendation. The demo SHALL be removable through `demo --reset`. Quickstart SHALL open `/decide` with a fresh ticket or print the URL if disabled or unavailable.

#### Scenario: Headless non-interactive setup

- **WHEN** setup runs without a terminal and with `--no-browser`
- **THEN** setup provisions without prompts and prints a one-use review URL.

#### Scenario: Opt out of the demo

- **WHEN** the operator uses `--no-demo`
- **THEN** setup skips demo creation and opens or prints review for their project board and onboarding.

### Requirement: Client and preference guidance

Quickstart SHALL complete without a Claude Code plugin installation prompt. It SHALL provide the install and uninstall instructions, Claude launch guidance, Codex docs path, preference file, start and stop commands and log path.

#### Scenario: Quickstart with Claude Code

- **WHEN** quickstart runs inside an installed Claude Code plugin
- **THEN** it provisions the local board without requesting installation consent in the terminal.

#### Scenario: Respond to the Claude plugin offer

- **WHEN** Claude Code is available, the plugin is absent and the operator explicitly passes `--install-plugin`
- **THEN** quickstart runs the displayed install command and prints launch and uninstall guidance.

#### Scenario: Accept defaults with Claude available

- **WHEN** the operator runs quickstart with Claude Code on PATH
- **THEN** quickstart skips installation unless `--install-plugin` is given.

#### Scenario: Quickstart runs with an installed plugin

- **WHEN** the operator passes `--install-plugin` and the plugin is already installed
- **THEN** quickstart skips installation and prints launch guidance.

#### Scenario: Claude Code is missing

- **WHEN** the Claude Code CLI is absent
- **THEN** quickstart explains that Claude Code is unavailable and completes the board setup.
