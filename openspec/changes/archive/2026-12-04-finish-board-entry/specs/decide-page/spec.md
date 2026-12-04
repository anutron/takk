## MODIFIED Requirements

### Requirement: Scoped human review

The service SHALL serve a data-free `/decide` shell independently of agent clients. It SHALL temporarily redirect GET and HEAD requests for `/` and `/decide/` to the origin-relative `/decide` path, preserving the original query string. Redirects SHALL be non-cacheable and suppress referrer disclosure. The page SHALL remove the fragment from the address bar and history before its first network request for board data and exchange a short-lived, single-use ticket for a same-origin, expiring board-scoped session. Session credentials SHALL stay in the service's HTTP-only cookie. Protected responses SHALL be non-cacheable, and cookie-authenticated mutations SHALL require Origin and CSRF checks. Board and item URL selection SHALL grant no access. On expiration or revocation the page SHALL keep written drafts recoverable and explain how to reopen a review session. It SHALL make requests only to its own origin. On a local board hostname, the unavailable session screen and address setup completion FYI SHALL give the command to print a fresh one-use link for the configured origin. The whole-page empty state SHALL offer the same copyable example prompt as the first-post walkthrough.

#### Scenario: Open the advertised board address

- **WHEN** a client requests `/` or `/decide/` using GET or HEAD
- **THEN** it receives an origin-relative redirect to `/decide` with any query string preserved and no session credentials in the response

#### Scenario: Open the preferred domain for the first time

- **WHEN** a local reviewer visits the confirmed HTTPS hostname with only a localhost session
- **THEN** the page gives the command to print a fresh review link while withholding board data
- **AND** opening that link creates a scoped session on the HTTPS hostname

#### Scenario: Try posting from the empty state

- **WHEN** the reviewer has no visible boards and copies the sample prompt
- **THEN** the clipboard contains the same prompt as the first-post walkthrough for posting a sample decision or another enabled item kind

#### Scenario: A ticket is replayed

- **WHEN** a valid launch ticket has already been exchanged
- **THEN** a second exchange cannot create a session

#### Scenario: Access is revoked mid-session

- **WHEN** the human tries to read or answer after a board grant has been removed
- **THEN** the service denies access even if the browser session is still live and the page preserves written feedback for recovery

#### Scenario: Open the shell

- **WHEN** a client visits the page with a launch ticket
- **THEN** the ticket is removed before exchange and the page makes no third-party requests

#### Scenario: A host launcher reuses the open page

- **WHEN** a host replaces the open page's fragment with a fresh ticket and board or item focus
- **THEN** the page removes the fragment, waits for in-flight mutations before exchanging the ticket and applies the authorized focus while preserving drafts
- **AND** an unavailable session or blocked close offers the host return link when configured
