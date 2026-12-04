## Context

The process record provides the trusted listener address for health and shutdown. Quickstart may open the browser on another hostname.

## Goals / Non-Goals

**Goals**

- Reuse the initial browser sign-in when opening the address reported by start or status.

## Decisions

- Keep the process record as the source for health and shutdown. Derive the browser address from the active port for localhost or use the configured HTTPS domain when the settings match the running server.
- Use the same recovery instructions in the setup and lifecycle output.

## Risks / Trade-offs

- Configuration may be edited before restart. When it differs from the active process, use the verified listener's port.
