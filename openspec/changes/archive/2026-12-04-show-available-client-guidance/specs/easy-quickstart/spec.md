## MODIFIED Requirements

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

#### Scenario: Run from a standalone CLI

- **WHEN** the executable has no checkout containing the plugin and Codex guide
- **THEN** quickstart provides the marketplace command and points to the published Codex guide. It SHALL offer a one-session launch only when the local plugin manifest exists.
