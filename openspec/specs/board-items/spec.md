# board-items Specification

## Purpose

Define board ownership, kind configuration, item revisions and the rules for applying human responses.
## Requirements
### Requirement: Configurable board ownership

The service SHALL resolve an authorized default board idempotently by installation namespace and configured project, session or named ownership key. It SHALL report missing required context. With manual override enabled, an agent with board-create permission SHALL be able to create a named board and select an accessible explicit board per request or for its session.

#### Scenario: Linked worktrees share the project board

- **WHEN** Two registered worktrees of the same repository resolve their defaults in project mode
- **THEN** Both receive the same board ID

#### Scenario: Manual selection is session-scoped

- **WHEN** An authorized agent creates and selects a named override
- **THEN** Future posts from that session use the selected board, while existing items and other sessions retain their board

### Requirement: Declarative, versioned kinds

The service SHALL ship decision, FYI, action and todo definitions and allow authorized API callers to publish arbitrary namespaced kinds within configured resource limits. Each immutable version SHALL define usage guidance, fields, states, transitions, presentation and delivery. Existing items SHALL retain their stored version until an explicit validated migration or a validated integration re-kind. Kind definitions SHALL use supported declarative primitives and MUST NOT execute code or grant access. Enabling a published kind on one board SHALL leave the enabled kinds on other boards intact.

#### Scenario: An installation enables seven kinds

- **WHEN** An authorized caller publishes three custom kinds and enables them alongside the four presets
- **THEN** Agents can discover all seven with their purposes and post items that validate against the selected definitions

#### Scenario: A kind definition changes

- **WHEN** An item pinned to version one is read after version two is published
- **THEN** Its validation, history and controls still use version one

### Requirement: Item state and revisions

The service SHALL persist stable item and board IDs, kind version, subject and body, typed fields, revision, state, timestamps and actor attribution. It SHALL validate field values and transitions against the pinned definition and actor grants. A material edit SHALL mark the item unread for a kind configured for that behavior. A read acknowledgment MUST NOT clear attention on a newer revision.

#### Scenario: An edit races a read acknowledgment

- **WHEN** An agent materially edits the item after a human opens the previous revision
- **THEN** The older read acknowledgment cannot mark the edited revision read

### Requirement: Preset transitions

Decision SHALL support free-text or structured answers, including a required note for an alternate choice when configured, and non-resolving comments. Its latest version SHALL also support dismissal, with a notice for human dismissal. An agent SHALL be able to dismiss only decisions they authored or are assigned. FYI SHALL support read, comment and silent dismiss. Action SHALL support defer and done. Todo SHALL support readiness or trigger metadata, human start and done or dropped. Started todos SHALL remain open. In the latest preset, administrators, integrations and agents who authored the item or are assigned to it SHALL be able to resolve a started todo. Command and trigger fields SHALL be descriptive.

#### Scenario: Starting a todo preserves its work

- **WHEN** A human starts a current, open todo with trigger metadata
- **THEN** It stays open with a start timestamp and the original trigger
- **AND** an authoring or assigned agent, integration or administrator can resolve it while a human cannot mark it done or dropped

#### Scenario: New preset versions are released

- **WHEN** a new decision, FYI or todo is posted after an updated preset is published
- **THEN** the new item uses the latest definition and existing items retain the transitions of their pinned version

#### Scenario: Invalid action outcome

- **WHEN** A human attempts to drop an action item
- **THEN** The transition is rejected and creates no completion notice

### Requirement: Durable response history

The service SHALL preserve answer choices, notes and server-validated annotations in board history. Annotations SHALL preserve stable IDs, type, range context, quote and optional comment where allowed. A deletion suggestion SHALL remain feedback. A comment-only decision SHALL remain open without changing its revision or read state.

#### Scenario: Annotating a decision

- **WHEN** A human comments on a selected quote with a deletion suggestion
- **THEN** The original text and item revision remain intact and the annotation is recoverable from the receipt

#### Scenario: Feedback on a closed item

- **WHEN** A fresh answer or annotation targets an already resolved decision
- **THEN** The operation is rejected and creates no success receipt or notice
