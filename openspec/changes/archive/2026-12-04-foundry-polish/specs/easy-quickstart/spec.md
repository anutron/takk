## MODIFIED Requirements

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
