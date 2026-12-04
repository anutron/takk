## ADDED Requirements

### Requirement: Brand-free board tools

The MCP server SHALL provide `board_post`, `board_list`, `board_update` and `board_resolve` using the same authorization, validation and persistence operations as REST. It SHALL support default board resolution, listing and creation of authorized boards, explicit board selection, supported transitions and retrieval of current and resolved items.

Tool inputs SHALL follow these signatures. Brackets denote optional arguments.

| Tool | Arguments |
| --- | --- |
| `board_post` | `kind, subject, body [, board_id, fields, assignee, actor]` |
| `board_list` | `[board_id, kind, state, include_closed, include_deferred, after_id, limit]` |
| `board_update` | `item_id, expected_revision [, subject, body, fields, actor]` |
| `board_resolve` | `board_id, item_id, expected_revision, action_id, action [, choice, note, annotations, actor]` |
| `board_list_boards` | `[after_id, limit]` |
| `board_create` | `name [, select_for_session]` |
| `board_select` | `board_id` (zero clears the selection) |
| `board_kinds` | `[board_id]` |
| `board_answers` | `board_id [, cursor, limit, wait_seconds]` |
| `board_acknowledge` | `board_id, notice_ids` |
| `board_receipt` | `board_id, action_id [, principal_id]` |

Item edits SHALL use the pinned kind and revision. The `fields` object SHALL use the discovered kind schema. Omitted fields SHALL be preserved in a patch. Explicit JSON null SHALL remove a field when permitted by the kind.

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

### Requirement: Local MCP transports

The daemon SHALL expose authenticated Streamable HTTP at `/mcp` on the shared loopback listener. The `mcp` subcommand SHALL proxy stdio tool discovery and calls to the running daemon. The proxy SHALL read its bearer token from the product-prefixed `TOKEN` environment variable.

#### Scenario: A stdio agent posts an item

- **WHEN** A stdio client forwards an authorized post and an HTTP client lists that board
- **THEN** Both clients see the same persisted item and authorization rules
