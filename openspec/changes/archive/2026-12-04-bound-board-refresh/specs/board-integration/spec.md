## ADDED Requirements

### Requirement: Start following at the current event head

REST and the Go client SHALL expose an opaque current event cursor without reading event history. Explicit board and cross-board scopes SHALL use the same authentication and visibility rules as the event stream. A cursor SHALL observe committed event sequence and retention metadata together.

#### Scenario: A write races the head read

- **WHEN** an authorized client reads the head while a write commits
- **THEN** the cursor includes the write or the next event pages deliver it once
- **AND** every later event appears once as the client advances the cursor, subject to the existing event retention rules

#### Scenario: A scoped session reads the event head

- **WHEN** a human session requests the head for an allowed board, a different board, or the cross-board scope
- **THEN** only the allowed board request returns a cursor

### Requirement: Page through recent finished items

REST and the Go client SHALL support an opt-in board item order that returns only terminal items by terminal timestamp descending and item ID descending. The query SHALL support a bounded limit, kind inclusion and exclusion, and opaque cursor pagination using indexed traversal. The query SHALL apply the existing board visibility rules and SHALL omit whole-board counts to avoid scanning unrelated items. Existing item requests SHALL retain their current representation and behavior.

A continuation cursor SHALL be valid only for the same board and kind, excluded kind, and state filters. A backward clock step can place a newly finished item below an issued cursor.

#### Scenario: Filter and page through finished history

- **WHEN** a caller requests recent terminal items, excludes Task, and advances the returned cursor
- **THEN** only matching terminal items appear from newest to oldest with higher IDs first for equal finish times
- **AND** a page with no further matches omits a continuation cursor

#### Scenario: Continue with different filters

- **WHEN** a caller reuses a continuation cursor with a different kind, excluded kind, or state
- **THEN** the API rejects the request with HTTP 400

#### Scenario: Read history outside a session scope

- **WHEN** a scoped human session requests recent terminal items on a board it cannot see
- **THEN** the API rejects the request using the existing board visibility rules
