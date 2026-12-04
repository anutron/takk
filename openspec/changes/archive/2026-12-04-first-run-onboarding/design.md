## Context

Quickstart already provisions local credentials, a detached service and a demo. Decide already supports live updates, decision responses and action cards.

## Goals / Non-Goals

Use the existing review experience to configure a local installation. Prebuilt binary downloads are a follow-up.

## Decisions

- Persist progress with system-owned board items. Reconcile accepted decisions on the server so that refreshes and restarts can resume setup.
- Apply choices to config.toml and use the shared board service for live settings. Keep the managed listener on loopback.
- Provision only the user-owned puma-dev mapping. Generate commands from the user's existing suffix list and activate the HTTPS origin after a health check succeeds.
- Count a real agent post through the shared board service so either agent transport can finish setup.

## Risks / Trade-offs

- A proxy may be unavailable for an extended period. Its action stays open until the HTTPS health check succeeds.
- Link and cookie handling must agree on each approved host. Preserve the loopback origin and validate browser requests against their own approved origin.
