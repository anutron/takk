## ADDED Requirements

### Requirement: Brand-free board tools

The MCP server SHALL provide `board_post`, `board_list`, `board_update` and `board_resolve` using the same authorization, validation and persistence operations as REST. It SHALL support default board resolution, listing and creation of authorized boards, explicit board selection, supported transitions and retrieval of current and resolved items.

#### Scenario: An item crosses surfaces

- **WHEN** An agent posts via MCP and a human answers through Decide
- **THEN** The agent can recover the persisted answer and outcome through MCP

#### Scenario: An agent lacks a transition grant

- **WHEN** The agent invokes `board_resolve` on an item that requires a human answer
- **THEN** The service rejects it under the same rules as REST

### Requirement: Kind discovery and inbox tools

MCP SHALL expose the enabled kind catalog and current usage guidance for an accessible board. MCP SHALL let a registered recipient poll its durable inbox, recover full feedback and explicitly acknowledge handled entries. Agent-facing tool names, instructions and payloads SHALL use the generic board vocabulary.

#### Scenario: A skill encounters a custom kind

- **WHEN** An agent discovers kinds before selecting one for a post
- **THEN** It sees the enabled custom kind and its author-provided purpose

#### Scenario: A poll is interrupted

- **WHEN** An agent disconnects after receiving feedback and before acknowledging it
- **THEN** The same notice remains available when the agent reconnects
