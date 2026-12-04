## Why

Integration review identified gaps when boards prune events independently, the demo deletes its items, and proxies pass forwarded headers.

## What Changes

- Detect newly pruned events on any accessible board during cross-board replay.
- Retain allocation state after item removal.
- Require explicit forwarded-header trust and validate canonical browser origins at startup.

## Capabilities

### New Capabilities

### Modified Capabilities

- `board-integration` strengthens replay, stable IDs and proxy configuration.

## Impact

SQLite storage and replay, embedded options, standalone configuration and browser session handling.
