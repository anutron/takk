## MODIFIED Requirements

### Requirement: Counts and delivery across boards

REST and the Go client SHALL return open, deferred, closed, unread attention and ready counts with per-kind counts for requested boards or all accessible boards. Ready SHALL count open, non-deferred items without a pending trigger independently of read state. Administrators and integrations SHALL be able to list and acknowledge their inbox without selecting a board and read events across accessible boards. Notices and events SHALL identify their board. Notice feedback SHALL provide the actor's display name and retain the existing summary.

#### Scenario: Monitor several boards

- **WHEN** an integration reads counts, events and inbox without selecting a board
- **THEN** the response covers its accessible boards and it can acknowledge notice IDs from several boards together
- **AND** ready counts include read items and exclude pending triggers, deferred items and closed items

### Requirement: Import board history

REST and the Go client SHALL let an administrator import an atomic batch preserving explicit positive IDs, kind versions, content and fields, timestamps, state and terminal status, outcomes, resolver and source resolver role, resolution note and choice, read state, deferred and started timestamps, annotations and receipts. Retrying an identical import SHALL return the existing item. A differing payload for the same ID SHALL report a conflict identifying that ID. New item allocation SHALL continue above the imported IDs. Import SHALL produce no notices and preserve the supplied read state.

#### Scenario: Migrate with retries

- **WHEN** an administrator imports history and repeats the same batch
- **THEN** both calls return the same items and history, the inbox is unchanged and a later post gets a higher ID
- **AND** a conflicting retry leaves the batch unchanged and identifies the conflicting item

## ADDED Requirements

### Requirement: Integration item mutations

REST and the Go client SHALL allow administrators and integrations to re-kind open, unstarted items to a kind enabled on their board, pinning its latest definition and replacing all fields. They SHALL support a forced refresh even with identical content. Both SHALL check the expected revision, bump authored revision and timestamp once, clear read, emit an updated event and create no notice. Re-kind SHALL preserve ID, creation time and deferral.

#### Scenario: Convert or refresh an item

- **WHEN** an authorized writer re-kinds or forces a refresh at the current revision
- **THEN** readers see one new authored revision and no notice
- **AND** re-kind rejects a started item or a target enabled only on another board

### Requirement: Revision-neutral integration fields

REST and the Go client SHALL let an administrator or integration update only declared integration-only fields of an open item using the expected authored revision and storage generation. Evidence writes SHALL emit an updated event on change and preserve authored revision, updated timestamp, read state and draft validity. They SHALL generate no notice.

#### Scenario: Two evidence writers observe the same revision

- **WHEN** competing writers submit different evidence from the same storage generation
- **THEN** the first changes the fields and the second gets a conflict
- **AND** a response drafted at that authored revision remains valid

### Requirement: Role-aware terminal transitions

REST and the Go client SHALL support dismissal of decisions and FYIs by a human, agent, integration or administrator, accepting an optional note through 64 KiB. Human decision dismissal SHALL produce feedback, including for an empty note. Other decision dismissals and all FYI dismissals SHALL be silent. A close SHALL advance authored revision and timestamp, retain read state, record resolver role and emit an event. Started todos SHALL allow non-human completion or drop while rejecting human completion or drop. Action and todo feedback SHALL retain its existing delivery behavior. An authorized administrator or integration SHALL be able to patch declared integration-only fields in the same CAS as an eligible terminal transition and optionally check the storage generation. A custom kind SHALL be able to require drop feedback and suppress notices for selected roles. Terminal fields SHALL survive restart and import.

#### Scenario: Close with role and fields

- **WHEN** a non-human closes a started todo or atomically closes a custom task with an authorized field patch
- **THEN** the close and fields persist in one revision with the authenticated role and delivery prescribed by the transition
- **AND** a rejected revision or invalid patch leaves the item open

### Requirement: Audited human relay and frozen receipts

REST and the Go client SHALL support an explicit relay for the registered human on responses and attention actions, available to administrators and integrations with response and delegation grants. Relay SHALL use human authorization and receipt identity and persist the authenticated relay for audit. A response receipt SHALL freeze the original revision and timestamp and return both on retry.

#### Scenario: Retry through a different path

- **WHEN** an authorized relay writes an action for the registered human and that human retries the same action directly
- **THEN** both calls return the original receipt in the human namespace and one notice at most
- **AND** the audit identifies the relay and human transition restrictions apply
