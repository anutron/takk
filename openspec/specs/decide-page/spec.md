# decide-page Specification

## Purpose

Define the browser review session and how people inspect items, draft responses and recover interrupted submissions.
## Requirements
### Requirement: Scoped human review

The service SHALL serve `/decide` independently of agent clients. A short-lived, single-use launch ticket SHALL exchange for a same-origin, expiring board-scoped session. The page SHALL remove the ticket fragment before exchange. Protected responses SHALL be non-cacheable, and cookie-authenticated mutations SHALL require Origin and CSRF checks.

#### Scenario: A ticket is replayed

- **WHEN** A valid launch ticket has already been exchanged
- **THEN** A second exchange cannot create a session

#### Scenario: Access is revoked mid-session

- **WHEN** A human tries to read or answer after the board grant has been removed
- **THEN** The service denies access even if the browser session is still live

### Requirement: Kind-driven review controls

The page SHALL group and display accessible items from their pinned kind definitions and provide controls allowed for the human principal, including supported answers, comments and annotations. It SHALL render unsupported optional hints as labeled field values and display user text and permitted links safely. It MUST NOT execute command fields.

#### Scenario: Reviewing a caller-defined kind

- **WHEN** A custom kind defines fields, an answer transition and an unsupported optional display hint
- **THEN** The page displays the fields with a generic fallback and offers the authorized answer control

### Requirement: Recoverable review

The page SHALL show current counts and distinguish open, deferred and historical items. It SHALL preserve drafts during transport errors and retain action IDs for uncertain submissions. For a partial batch it SHALL show individual outcomes and retain failed input for correction or retry.

#### Scenario: A batch partially succeeds

- **WHEN** One answer commits and another conflicts because the item changed
- **THEN** The page records the successful outcome and preserves the conflicting answer draft for review

#### Scenario: The connection drops after save

- **WHEN** The browser receives no response to a batch it sent
- **THEN** It can retry the frozen submission with the same action IDs and recover the original receipts

### Requirement: Local owner review

Local setup SHALL grant its human reviewer access to the checkout's active board and its demo board. The CLI SHALL use the stored human credential for local Decide requests without explicit bearer credentials. The existing membership, board scope and ticket expiry SHALL apply.

#### Scenario: Review the project without manual credentials

- **WHEN** a local owner opens the project board after setup
- **THEN** the ticket can be exchanged for a human browser session without creating an administrator token or making a membership request.
