## ADDED Requirements

### Requirement: Local owner review

Local setup SHALL grant its human reviewer access to the checkout's active board and its demo board. The CLI SHALL use the stored human credential for local Decide requests without explicit bearer credentials. The existing membership, board scope and ticket expiry SHALL apply.

#### Scenario: Review the project without manual credentials

- **WHEN** a local owner opens the project board after setup
- **THEN** the ticket can be exchanged for a human browser session without creating an administrator token or making a membership request.
