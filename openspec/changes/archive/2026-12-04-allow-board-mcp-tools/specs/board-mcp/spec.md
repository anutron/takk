## ADDED Requirements

### Requirement: User consent for board tool approval

Claude quickstart and checkout quickstart that installs the Claude plugin SHALL offer the user a one-time choice to approve calls to the board MCP server, with Yes as the default interactive choice. A headless run SHALL wait for explicit consent before changing user permissions. Approval SHALL merge only the installed board server's allow rule into the Claude Code user settings while preserving other settings. Declining SHALL be remembered. Repeating setup SHALL preserve the decision and SHALL NOT duplicate rules. Checkout uninstall SHALL remove only the exact allow rule added by this setup. Board usage guidance SHALL direct agents to use MCP for board operations.

#### Scenario: The user accepts the offer

- **WHEN** The user accepts the approval in Claude or checkout quickstart
- **THEN** Claude Code user settings allow the plugin's MCP tools across projects
- **AND** Other permission entries and settings are preserved

#### Scenario: The user declines the offer

- **WHEN** The user declines and later repeats quickstart
- **THEN** The settings remain untouched and the installer skips the offer

#### Scenario: Checkout uninstall cleans up its rule

- **WHEN** The user runs checkout uninstall
- **THEN** The installer removes its own rule and preserves rules that the user configured independently
