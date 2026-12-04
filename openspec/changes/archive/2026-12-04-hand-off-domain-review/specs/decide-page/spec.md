## ADDED Requirements

### Requirement: Open the confirmed domain from local review

The local Decide address setup completion FYI SHALL let an active local reviewer open the confirmed HTTPS address. The action SHALL issue a fresh, single-use ticket only after validating the local browser session, same-origin request, CSRF token and current HTTPS listener identity. The exchanged session SHALL use the same principal and board scope and SHALL expire no later than the source session. The ticket SHALL be redeemable only at the confirmed HTTPS origin. The FYI SHALL retain terminal recovery instructions.

#### Scenario: Continue review on the new address

- **WHEN** a reviewer opens the confirmed domain from the completion FYI while their local session is active
- **THEN** Decide opens there with the same board access and focuses the selected board.

#### Scenario: Reject unauthorized handoff

- **WHEN** the request lacks an active browser session, comes from another origin, lacks a valid CSRF token, or the HTTPS address fails to confirm the current listener
- **THEN** the service does not issue a link.

#### Scenario: Reject misuse of a handoff ticket

- **WHEN** a handoff ticket is exchanged on another origin, reused, or expired
- **THEN** the exchange does not create a browser session.
