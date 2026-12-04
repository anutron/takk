## ADDED Requirements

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
