## ADDED Requirements

### Requirement: Request-time human board visibility

Human credentials SHALL have access only to boards that are both authorized by their existing scope and membership and currently visible. Board operations and board-scoped item reads, item writes, receipts, counts, and delivery SHALL enforce this check at request time. Collection operations SHALL omit hidden boards. A request targeting a hidden board SHALL receive the existing out-of-scope error, which is 404 on item-ID routes and 403 on board-scoped routes. Administrator and integration credentials SHALL retain their existing permissions on hidden boards, including privileged operations that check a target principal's membership.

#### Scenario: Hide a board after issuing a review session

- **WHEN** a board in a valid human session's scope becomes hidden
- **THEN** direct board and item reads, item lists, response and attention mutations, explicitly requested counts, and permitted board-scoped delivery requests are rejected as out of scope
- **AND** aggregate board lists and counts omit the board
- **AND** administrators and authorized integrations can still read it

#### Scenario: Restore visibility

- **WHEN** the board becomes visible again while the session and its original board access remain valid
- **THEN** the same session can read and respond on the board

#### Scenario: Hide a board between ticket mint and exchange

- **WHEN** every board authorized by a human review ticket is hidden before exchange
- **THEN** exchange is forbidden
- **AND** an attempt to mint a new review ticket for a hidden board is forbidden

#### Scenario: Assign work on a hidden board

- **WHEN** an administrator assigns an item to a human board member or issues that member a scoped bearer token while a board is hidden
- **THEN** the administrative operation succeeds
- **AND** the member's credential is denied access to the board until it is visible again
