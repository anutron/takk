## Why

The CLI prints the listener address for browser review, where a browser signed in at the configured hostname cannot see its session. The recovery command also requires a CLI on PATH even for checkout installs.

## What Changes

- Show the browser review address in start and status.
- Print a recovery command using the current executable path.

## Capabilities

### New Capabilities

### Modified Capabilities

- `persistent-local-service` covers the review address and recovery command shown by the local lifecycle.

## Impact

Local lifecycle CLI commands, tests, and setup documentation.
