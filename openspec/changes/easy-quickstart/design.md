## Context

The checkout already builds a Go CLI, uses SQLite for board records and can exchange one-use browser tickets. Setup currently requires an operator to connect those parts manually.

## Goals / Non-Goals

- Provision and reuse local data, credentials and service.
- Give the operator a scoped human ticket and a removable example board.
- Keep onboarding outside the Decide frontend and keep agent-client configuration under operator control.

## Decisions

- Keep setup in Go and use a POSIX wrapper to invoke the existing build.
- Reuse the project token if it remains valid. Provision a private local human credential and grant membership through the local database CLI. Use the existing ticket API for review.
- Keep the detached HTTP daemon on IPv4 loopback. Associate service ownership with a locked runtime record containing its PID, origin and private shutdown credential. Browser and lifecycle requests target that exact service.
- Create all demo items in a transaction on a separate board with a fixed demo identity. Remove demo content and invalidate demo access on reset.
- Offer Anthropic's session-only plugin launch command, leaving execution to the operator after company approval.

## Risks / Trade-offs

- A changed port or preference applies after stopping and restarting the daemon.
- A headless operator needs to open the one-use link within 90 seconds.

## Migration Plan

Preserve existing credentials and config when possible. Apply any SQLite migration via normal startup.

## Open Questions

None.
