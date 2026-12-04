# Board integration specification

## Purpose

Let embedded and standalone consumers manage board hierarchies, migrate history, and serve scoped browser review through a reverse proxy.
## Requirements
### Requirement: Integration board metadata

REST and the Go client SHALL expose board metadata including a namespace-unique optional external key, optional parent board ID, sort order, title and hidden flag. Administrators and integrations SHALL be able to create or retrieve a board by key and update metadata. Parents SHALL be existing boards in the namespace and the child SHALL never appear in its own ancestry.

#### Scenario: Synchronize a roster

- **WHEN** an integration retries a keyed create and updates the board title, parent, sort order and visibility
- **THEN** the same board ID and the updated metadata appear in the boards list
- **AND** a missing parent or cyclic relationship is rejected

### Requirement: Counts and delivery across boards

REST and the Go client SHALL return open, deferred, closed and unread attention counts with per-kind counts for requested boards or all accessible boards. Administrators and integrations SHALL be able to list and acknowledge their inbox without selecting a board and read events across accessible boards. Notices and events SHALL identify their board. Notice feedback SHALL provide the actor's display name and retain the existing summary.

#### Scenario: Monitor several boards

- **WHEN** an integration reads counts, events and inbox without selecting a board
- **THEN** the response covers its accessible boards and it can acknowledge notice IDs from several boards together

### Requirement: Import board history

REST and the Go client SHALL let an administrator import an atomic batch preserving explicit positive IDs, kind versions, content and fields, timestamps, state and terminal status, outcomes, resolver, resolution note and choice, read state, deferred and started timestamps, annotations and receipts. Retrying an identical import SHALL return the existing item. A differing payload for the same ID SHALL report a conflict identifying that ID. New item allocation SHALL continue above the imported IDs. Import SHALL produce no notices and preserve the supplied read state.

#### Scenario: Migrate with retries

- **WHEN** an administrator imports history and repeats the same batch
- **THEN** both calls return the same items and history, the inbox is unchanged and a later post gets a higher ID
- **AND** a conflicting retry leaves the batch unchanged and identifies the conflicting item

### Requirement: Integration-only kind fields

A versioned kind definition SHALL support fields writable only by administrators or integrations and JSON data up to 64 KiB. REST and the Go client SHALL expose the field definition and enforce access for writes.

#### Scenario: Share task evidence

- **WHEN** an integration writes protected fields and a human attempts to change one
- **THEN** authorized readers see the data and the human write is refused

### Requirement: Proxied human review

Human tickets SHALL support at least 256 boards by default with the limit configurable by the embedder. REST and the Go client SHALL accept an optional return link and expose it on the current session. Decide SHALL show the link. Embed options and standalone configuration SHALL accept trusted browser origins. A browser session SHALL work over the existing Decide and API paths through a proxy and reject cross-origin requests outside its bound origin.

#### Scenario: Review through a trusted proxy

- **WHEN** a ticket with a return link is exchanged and used on a configured HTTP or HTTPS origin
- **THEN** the session cookie authenticates the API requests and Decide displays the return link
- **AND** a request from a different untrusted origin is refused

### Requirement: Cross-board retention gaps

A resumed cross-board event stream SHALL signal resnapshot if a newly advanced retention floor on any accessible board exceeds the cursor position. An initial scan SHALL be able to page through events retained when it starts.

#### Scenario: A quiet board prunes behind a busy board's floor

- **WHEN** a quiet board prunes events past a reader's cursor after the scan starts
- **THEN** the next page signals resnapshot even if another board already has a higher floor

### Requirement: Retired item identities

Automatically allocated item IDs SHALL increment above the largest item ID recorded since allocation tracking began. Deleting an item SHALL retire its ID so later posts or imports cannot reuse it. An administrator may import an unused ID below the allocation high-water mark.

#### Scenario: Remove demo items

- **WHEN** deleting a demo removes the current highest item ID
- **THEN** a new item gets a higher ID and importing the removed ID reports a conflict

### Requirement: Explicit proxy forwarding trust

Forwarded origin headers SHALL be ignored by default. An embedder or operator MAY opt in to forwarded host and scheme handling for canonical origins listed in the trusted allowlist. Startup SHALL reject noncanonical entries such as default-port suffixes or uppercase hosts.

#### Scenario: Spoofed forwarding by a direct client

- **WHEN** a client sends forwarded origin headers with forwarding disabled
- **THEN** the headers do not authorize exchanging its ticket

#### Scenario: Invalid configured origin

- **WHEN** the allowlist contains an origin the browser would normalize, such as `https://BOARD.test:443`
- **THEN** configuration fails validation
