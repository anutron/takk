## Context

Browser cookies are scoped to their host. Existing one-use tickets bootstrap a session without exposing the signing-in credential.

## Goals / Non-Goals

**Goals**

- Let an authenticated reviewer open the confirmed address with the same board scope and remaining session lifetime.

## Decisions

- Expose a same-origin POST action on the local listener. Require its browser cookie and CSRF token. Derive the destination from a health probe of the configured address and compare the response with the current listener identity.
- Issue a short-lived ticket at click time. Bind it to the HTTPS origin at exchange time and keep the original issuer, principal, board scope and expiration. Render the action on the completion FYI. Settings can call the same action.

## Risks / Trade-offs

- The new domain can stop responding. Keep the terminal recovery guidance and leave the current browser page available.
