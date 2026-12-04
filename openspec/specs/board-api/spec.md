# board-api Specification

## Purpose

Define the standalone service, its versioned REST contract and the scope of human and agent credentials.

## Requirements

### Requirement: Standalone service

A single long-running Go binary SHALL serve versioned JSON REST, MCP and `/decide` with persistent SQLite in local single-user and independently hosted single-user deployments. Local mode SHALL bind on loopback by default and protected connections off loopback SHALL use TLS.

#### Scenario: Hosted use survives restart

- **WHEN** A standalone installation receives an item over REST and restarts against its existing database
- **THEN** The authorized human can still see the item in Decide

#### Scenario: An operator exposes the service off loopback

- **WHEN** The operator configures a non-loopback listener
- **THEN** Startup requires a TLS certificate and private key, and Decide exchanges tickets only on the same HTTPS origin

### Requirement: Scoped principals

The REST API SHALL authorize administrator, integration, agent and human principals with principal-specific grants. Agent credentials SHALL bind to registered identity and session. The service SHALL check expiry, revocation, board membership and operation grants on every operation, including polls. Delegated integration writes SHALL preserve the audited actor. Board creation and kind authorship SHALL be distinct grants.

#### Scenario: A caller supplies another board ID

- **WHEN** An agent with access to one board supplies another board ID and a plausible project label
- **THEN** The request is denied and discloses no board contents

#### Scenario: A creator tries to publish a kind

- **WHEN** An agent with board creation permission lacks the kind-author grant
- **THEN** The kind definition is rejected

### Requirement: Board and item resources

Versioned REST SHALL expose board resolve, list, create and settings under `/api/boards/…`, including kind discovery, item listing and posting, and response batches. It SHALL expose direct item reads and mutation under `/api/items/…`. Item lists SHALL support filters and pagination and include counts and a replay cursor. Mutations SHALL check expected revisions where applicable.

#### Scenario: An agent posts then edits through REST

- **WHEN** It targets an accessible board and supplies the current expected revision on edit
- **THEN** Reads return the same item ID with a new revision

#### Scenario: A stale edit is submitted

- **WHEN** Another request already changed the revision
- **THEN** The API returns a conflict and leaves the current item intact

### Requirement: Idempotent action receipts

Response batches SHALL return per-action outcomes and persist accepted action receipts with action ID, payload fingerprint, original revision and full feedback. An exact retry SHALL replay the original receipt before checking the current item revision. Reuse of an action ID with different content SHALL conflict. Receipt recovery SHALL require the corresponding board and operation grants.

#### Scenario: Retry after later resolution

- **WHEN** A client retries an accepted comment after restart and a later answer changes the item state
- **THEN** It receives the original receipt without a duplicate change or notice

#### Scenario: A batch contains a stale action

- **WHEN** A second action in the same board batch is valid
- **THEN** The valid action commits, the stale action reports a conflict and only the accepted action produces a success receipt
