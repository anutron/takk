## Why

Hera’s board lets agents surface decisions and follow-ups, but its current storage, identity and delivery are coupled to Argus. Takk makes that workflow available to standalone agents and gives Argus a service it can adopt while preserving its existing board experience.

## What changes

- Define a standalone Go service with SQLite, a versioned REST API, MCP and the hosted `/decide` page.
- Configure board ownership, kinds, presentation, workflow and answer delivery. Ship decision, FYI, action and todo presets and support authorized caller-defined kinds.
- Deliver durable answers through an MCP inbox. Bundle an idle-wake Claude Code board mod, MCP configuration and skills. Codex and other hosts pull.
- Establish the project and CLI skeleton in this PR. Behavioral implementation begins after Aaron approves the founding change.

## Capabilities

### New capabilities

- `board-items` covers ownership, declarative kinds, item lifecycle and response history.
- `decide-page` covers the hosted browser board and its scoped review flow.
- `board-api` covers standalone hosting, REST, principal grants and mutation receipts.
- `board-mcp` covers agent tools, kind discovery and inbox consumption.
- `answer-delivery` covers durable delivery, replay, MCP pull and the Claude Code plugin and mod.

### Modified capabilities


## Impact

P0 introduces the service and its standalone interfaces. P1 packages the Claude Code workflow. P2 standalone trials inform integration readiness. P3 is a separate Argus change for the adapter and cutover. Distribution follows the planned repository transfer.
