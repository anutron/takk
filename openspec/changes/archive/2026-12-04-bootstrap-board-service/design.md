## Context

Argus stores Hera’s coordinator and solo task boards in SQLite. Its board tools derive caller identity from live Argus bindings, and human responses can atomically enqueue Hera messages. Argus also owns rail counts, task evidence, archive eligibility and resident permission grants. Takk extracts board storage, review and feedback while Argus keeps those policies.

The source is Argus’s reviewed `extract-board-service` design. Its deltas describe Argus’s future adapter and cutover. This change defines the standalone product contract.

## Goals / Non-goals

- Run a single Go binary with SQLite as an Iris-style background app. Serve REST, MCP and `/decide` locally and in an independent hosted deployment.
- Make board ownership, kinds and delivery configurable. Preserve inbox feedback across restarts and idle or offline sessions.
- Keep orchestration, git and PR evidence, execution approval, and PTY ownership with the host. Item commands and triggers are descriptions for the human or agent.
- Defer multi-user hosting, automatic item dependencies and Codex launch management.

## Decisions

### Service and deployment

A long-running process owns the SQLite database and shares application operations across REST, MCP and browser handlers. Its default local bind is loopback. The same binary supports standalone hosted single-user deployments with TLS off loopback and persistent storage. Argus connects as a separately configured integration principal.

### Rename-cheap naming

Use generic names in all contracts, packages and agent surfaces. Core primitives are board, item, kind, post, update, resolve, list, decide and answer. Use `board_post`, `board_list`, `board_update` and `board_resolve` in MCP, `/api/boards/…` and `/api/items/…` in REST, and `board-post` and related names for skills. Tool descriptions, prompts, payloads, and skill instructions use generic vocabulary. The derived MCP server registration name and plugin ID belong to installation metadata.

Keep the product name in one Go constant plus the module path. Derive the binary name, default data directory, MCP server name, environment prefix, plugin ID and service label from that constant. Generate branded distribution metadata from it when distribution is built. The requested `cmd/takk` path is the bootstrap entrypoint. Keep product logic in brand-free packages such as `internal/board`, `internal/store`, `internal/api` and `internal/mcp`.

### REST and principals

The API exposes versioned JSON contracts under `/api`. The table sketches resource families and leaves the version negotiation and exact schemas for the P0 contract.

| Resource | Contract |
| --- | --- |
| `/api/boards`, `/api/boards/resolve`, `/api/boards/{board}` | List, resolve, create and configure accessible boards. |
| `/api/boards/{board}/kinds`, `/api/kinds/{kind}` | Discover enabled kinds and usage guidance, and publish immutable versions with a kind-author grant. |
| `/api/boards/{board}/items`, `/api/items/{item}` | List, post, read and update items. Snapshots carry counts and a replay cursor. |
| `/api/boards/{board}/responses`, `/api/boards/{board}/receipts/{action}` | Submit answer, comment, annotation or transition batches and recover their per-action receipts. |
| `/api/events`, `/api/inbox`, `/api/inbox/ack` | Replay scoped events, poll durable recipient feedback and acknowledge handled entries. |
| `/api/agent-sessions`, `/api/human-tickets`, `/api/human-sessions` | Issue scoped agent sessions, mint launch tickets and exchange tickets for browser sessions. |

Separate administrator, integration, agent and human principals. Bind agent credentials to registered identities and stable session keys. Apply expiry, revocation, rotation, membership and operation grants on each request and poll. Treat provided paths, labels, thread IDs and board IDs as selection context. Audit the authenticated actor separately from the display label. Keep board creation and kind authoring as separate grants.

A human launch ticket travels in a URL fragment, is removed before exchange, and creates an expiring same-origin board-scoped session. Serve protected data with no-store. Use Origin and CSRF checks for cookie-authenticated mutations. Render user content and links safely. Keep service credentials out of browser storage and URLs.

### Ownership, kinds and state

An installation selects an ownership mode, namespace, optional default name and whether explicit overrides are allowed. Project mode uses a registered project identity or canonical Git root, mapping linked worktrees to the same project by default. Session mode uses a registered session key that survives reconnects. Named mode uses the configured name. Resolve idempotently by namespace and ownership key and report missing context. An authorized agent can create a named board for an override and target it per post or as its session selection. Existing items and other sessions retain their board.

Items carry stable IDs, a board, immutable kind version, subject, body, typed fields, revision, timestamps and actor attribution. Kind definitions include a namespaced key, labels, required purpose guidance, ordered field schema, initial and terminal states, actor-scoped transitions, validation predicates, presentation hints and delivery rules. Use bounded text, boolean, time, enum, reference and structured option fields. Options have stable keys and can carry a recommendation and rationale. Fall back to labeled fields when a presentation hint is unsupported. Validate every transition server-side. Kind definitions use declarative values and supported predicates, with access governed by the service. References can cite an item. Automatic dependency conditions, cycle rules and deleted-target semantics are later work.

| Default kind | Agent guidance and workflow |
| --- | --- |
| Decision | Ask for a human choice that determines how work proceeds. Accept free text or an option with a note when required. Comments leave the decision open. |
| FYI | Surface information. Support read, comment and silent dismissal. |
| Action | Ask the human to take a concrete step. Support defer and completion. A command field is descriptive. |
| Todo | Track future work and its readiness or trigger. Support start, done and dropped. A started todo stays open for the agent’s final resolution. |

The browser and Claude pane render from definitions and grants. The MCP skill discovers current purposes before selecting a kind.

### Receipts, events and delivery

Commit item state, receipts and corresponding events and inbox records together. Use expected revisions for edits and action IDs plus payload fingerprints for replay. Check an existing receipt before the current item revision so a successful action can be retried after a later edit. A changed payload with the same ID conflicts. A board response batch can accept some actions and reject others. Coalesce accepted notice-producing feedback into at most one summary per board batch, with durable pointers to complete feedback. Respect silent transitions.

Event replay is at least once with opaque ordered cursors, bounded long polling and an explicit resnapshot signal after retention gaps. Keep inbox feedback until explicitly handled, independent of feed retention. An event cursor or wake is separate from acknowledgment. Deduplicate by event and notice ID.

- **Claude Code.** The plugin packages MCP configuration, skills and the board mod. Prototype the composer counts band, inline pane with Open, Deferred and History, and `/board` commands with fabricated data at ordinary and narrow widths. Human-authorized pane sessions can answer. Agent-scoped panes show only agent controls and can open scoped human review. Use `$.clock.every` for bounded single-flight HTTP polls with backoff. Use `$.prompt.submit` for a fixed fetch hint only at an idle, empty composer without dialogs or queued human input. Fence late callbacks with a per-load boot ID. Use stable notices and a recipient-scoped claim to coalesce wake attempts across reloads and reconnects. Reconcile uncertain wake attempts before retrying. Keep reviewer text in the inbox, out of the submitted hint. Verify with Thanx’s managed plugin active.
- **MCP pull.** Users launch Codex and other agents as usual. Skills teach on-demand and turn-end inbox checks and acknowledgment of handled entries. Suitable host hooks prompt the same check. Idle sessions receive an answer on the next pull.
- **Later Codex options.** An opt-in `codex exec resume` adapter could wake registered unattended threads after proving exclusive ownership, with pull available whenever ownership is uncertain. A Codex app-server launcher is a separate decision that would require thread lifecycle management, recovery, execution host configuration and approval handling.

### How Argus will integrate

The Argus daemon will be the sole service client for its boards. It will map its stable role/task and item IDs, enforce Argus visibility, and keep existing Hera tools including `scope=task`, REST shapes, scoped Decide links and invalidations. TUI, web/PWA and macOS retain the current board entry points, drafts, counts, partial receipts, history and specialized controls. A fetch failure surfaces an outage or a stale snapshot and preserves retry identities. Solo task provisioning publishes the local owner binding and board only after the hosted board and first item are ready. Concurrent first posts share provisioning and have distinct action identities.

Argus will consume scoped service notices and persist their event IDs and self-addressed Hera outbox entries atomically before acknowledging handoff. Existing Hera delivery handles waking Argus-owned sessions, including Codex. Each board has one wake owner.

Task evidence stays in Argus and can be projected through revision-guarded, integration-only fields. Resident permissions stay in Argus, with a restricted board projection, explicit Argus authorization and durable reconciliation. Argus keeps the canonical tool input, launch checks and one-use grant transaction and overlays authoritative approval state on its views.

Argus archive and recovery will use authoritative service state and stable operation IDs. The later integration must fence writes through guarded archive decisions and reconcile forwarding, restore, deletion and handed-off PR settlement. If authoritative state is unavailable, Argus cannot verify guarded archive eligibility.

### Distribution

The initial repository and Go module path are `github.com/anutron/takk`. Transfer to `argus-foundry/takk` before anyone installs the plugin, per Thanx’s approved-source policy. Future packaging verifies service/plugin compatibility and the board mod runtime. The bootstrap PR ships source and plans only.

## Risks / Trade-offs

- Board access depends on the service. Use bounded deadlines, preserve drafts and retry identities, and surface stale or unavailable state.
- Wakes depend on host and composer availability. The durable inbox remains available independent of wake attempts.
- Definitions can outgrow presets. Validate bounded primitives and support generic editable and read-only views for enabled kinds.
- Later Argus cutover spans separate transactions. Use durable reconciliation, stable operation IDs and crash rehearsals.

## Migration plan

1. **P0.** Implement the core, REST, MCP and hosted Decide after approval.
2. **P1.** Prototype and verify the Claude Code plugin and mod. Exercise MCP pull for Codex and other agents.
3. **P2.** Run standalone trials before starting Argus cutover. Compare ownership and install choices across hosted browser, REST, generic MCP, Claude Code and manually launched Codex. Use the results to prepare distribution and integration.
4. **P3.** Plan and execute the Argus adapter and migration in a separate Argus change. Provision an isolated namespace, rehearse on backups, then pause board writes and stage an idempotent import. Preserve board/item IDs through mappings, revisions, full history, annotations, receipts and Task projections. Keep Hera delivery and resident grants local. Verify the imported state and initial event checkpoint before switching to one writer. Abort to the original store before any hosted mutation. After that point, rolling back requires a verified reverse export of accepted writes, receipts and checkpoints. Retire legacy board storage after parity and recovery checks.

## Open questions

- **Standalone trial defaults.** Which local installation and credential setup, ownership default, and manual override setting work best across standalone modes? Use trial results to settle the default install path before Argus integration.
