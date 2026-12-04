## Why

Quickstart registers a local board, but the installed plugin fails to connect in any directory without an existing project credential. The failed MCP handshake also hides the board tools if the service starts after the agent session.

## What changes

- Register a scoped credential on first use from an uninitialized directory after local setup.
- Make the installed plugin find the CLI from a checkout quickstart in any working directory.
- Keep MCP tools discoverable while the daemon is stopped and let tool calls recover after it starts.
- Put the recovery command in tool errors and the board usage skill.

## Capabilities

### New capabilities

### Modified capabilities

- `board-mcp` covers local MCP startup, automatic credential setup and recovery.

## Impact

The changes affect the CLI, its stdio transport and the Claude plugin launcher and skill.
