## Why

Argus needs to host the service and preserve its coordinator board history while using the public REST and Go client interfaces.

## What Changes

- Add board metadata, cross-board counts, inbox and events.
- Import historical items and feedback without notifying live consumers.
- Allow integrations to maintain custom kind data and issue scoped review links for a proxied Decide page.

## Capabilities

### New Capabilities

- `board-integration` covers the integration API, history import and proxied review.

### Modified Capabilities

## Impact

Board storage, REST, the Go client, embedded and standalone configuration, and Decide.
