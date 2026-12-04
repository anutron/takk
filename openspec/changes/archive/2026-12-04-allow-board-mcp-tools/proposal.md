## Why

An installed board plugin still asks for tool permission. A user should be able to approve the board tools once during setup.

## What changes

- Offer the board plugin's narrow Claude Code tool permission during quickstart.
- Remove the rule on checkout uninstall when quickstart added it.
- Direct agents to use the MCP tools for board operations.

## Capabilities

### New capabilities

### Modified capabilities

- `board-mcp` covers the Claude Code permission offer and cleanup.

## Impact

Quickstart and checkout uninstall can update one user-scoped Claude Code permission. The plugin skill and Codex setup guide explain client behavior.
