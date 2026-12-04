## Why

The coordinator board adapter needs shared mutation, audit and counting semantics to preserve existing board behavior through the public API.

## What Changes

- Add revision-checked re-kind, evidence-only update and forced refresh.
- Support role-aware closing, atomic integration field patches and audited human relay.
- Preserve resolver role and freeze original receipt timestamps.
- Report ready counts and retain board-local kind configuration and terminal fields.

## Capabilities

### Modified Capabilities

- `board-integration` gains the public primitives needed by embedded and standalone board consumers.
- `board-items` adds role-aware preset closure and explicit re-kind validation.
- `decide-page` keeps queued drafts current when refreshed evidence shares the authored revision.

## Impact

Board service, REST, exported Go client and compatibility tests.
