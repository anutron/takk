## Context

The standalone command owns the HTTP listener, local lifecycle and board service. Argus needs an HTTP handler it can serve on a separate loopback listener.

## Goals / Non-Goals

Export server lifecycle, credential bootstrap and REST transport. Host-specific lifecycle and the Argus adapter are outside this change.

## Decisions

- The embed package opens the database and mounts REST, MCP, Decide and health routes. The host owns its listener and shuts down HTTP before closing the database.
- Standalone serving opts into the root redirect and keeps its existing lifecycle and onboarding.
- The host supplies any previously saved administrator secret at bootstrap. Stable principal IDs are derived from caller-selected identifiers. The database stores token hashes, and the caller persists any new secret.
- Shared public wire types back both the REST client and the implementation. Contexts control cancellation and deadlines.
- The build tag version is available in both the CLI and a health response header. Release builds can override it via linker flags.

## Risks / Trade-offs

A host that loses its plaintext token needs to bootstrap with a new token. Startup fails if a supplied token cannot authenticate the requested administrator. Public wire types become dependencies for consumers.
