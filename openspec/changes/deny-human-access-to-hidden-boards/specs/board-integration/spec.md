## ADDED Requirements

### Requirement: Request-time human board visibility

Human credentials SHALL have access only to boards that are both authorized by their existing scope and membership and currently visible. Board operations and board-scoped item reads, item writes, counts, and delivery SHALL enforce this check at request time. Collection operations SHALL omit hidden boards, and an explicitly targeted hidden board SHALL receive the existing out-of-scope error. Administrator and integration credentials SHALL retain their existing permissions on hidden boards.

#### Scenario: Hide a board after issuing a review session

- **WHEN** a board in a valid human session's scope becomes hidden
- **THEN** direct board and item reads, item lists, response and attention mutations, explicitly requested counts, and permitted board-scoped delivery requests are rejected as out of scope
- **AND** aggregate board lists and counts omit the board
- **AND** administrators and authorized integrations can still read it

#### Scenario: Restore visibility

- **WHEN** the board becomes visible again while the session and its original board access remain valid
- **THEN** the same session can read and respond on the board
