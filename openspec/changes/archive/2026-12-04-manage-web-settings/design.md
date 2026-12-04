## Context

Onboarding updates board defaults and local preferences while the server runs. Listener configuration is fixed for the life of the server process. Login service state lives in launchd.

## Goals / Non-Goals

**Goals**

- Define a setting once with typed metadata, validation, and application behavior.
- Preserve unrelated TOML and use the existing service and domain workflows.

## Decisions

- Serve the editor from `/settings` using Decide styles. Build controls from the owner-only settings API and use the existing browser session, Origin, and CSRF checks.
- Serialize writes with onboarding in the server. Validate the resulting configuration before persisting it. Preserve unrelated TOML, including comments where practical, and atomically replace the file.
- Apply board defaults in the shared service. Reconcile the address through the existing puma-dev todo workflow. Read launchd installation state and use the existing service command for changes.
- Compare saved restart-only values to the running configuration so restart instructions survive a browser reload.

## Risks / Trade-offs

Listener and TLS changes can alter how the board is reached after a restart. Validate the whole listener configuration together and show the command for the active server mode.
