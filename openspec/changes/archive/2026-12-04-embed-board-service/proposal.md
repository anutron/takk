## Why

Argus needs to host the board service in its own process and consume its API through a pinned Go module.

## What Changes

- Export a server constructor and restart-safe credential bootstrap.
- Export a typed client for the versioned REST API.
- Report the module version and document the first tagged release.

## Capabilities

### New Capabilities

- `embedded-board-service` covers hosting, credentials, REST calls and releases.

### Modified Capabilities

None.

## Impact

The standalone command and Go consumers share the server wiring. The client uses the existing HTTP API.
