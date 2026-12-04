## Context

Takk already owns browser authentication, durable receipts, and generic kind definitions. The earlier port omitted the native opener and coordinator Task views.

## Goals / Non-Goals

Serve the same review workflow on Takk and on a trusted embedding origin. The host remains responsible for publishing its boards, kind definitions, and launch tickets.

## Decisions

- Traverse the authorized board roster by sibling sort order and board ID. Use empty ancestors as rail context and keep the selected board available.
- Project the integration’s task kind into the Tasks view from its pinned definition and fields. Preserve the generic fallback for other kinds.
- Keep finished Tasks behind an opt-in read and use the existing browser fragment hand-off for reused tabs.
- Keep the Takk REST API, cookie and CSRF checks, onboarding, and immutable responses, adapting the shared interaction details around them.

## Risks / Trade-offs

Task history must respect the same board grants as live review. Test it through the proxy and preserve the response queue across task inspection and relaunch.
