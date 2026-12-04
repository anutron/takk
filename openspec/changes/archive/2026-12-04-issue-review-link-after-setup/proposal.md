## Why

Quickstart issues a 90-second ticket before asking about the login service. A user who takes time to decide can receive an expired link, then be directed to a command that requires a CLI on PATH.

## What Changes

- Issue the link after the optional setup operations.
- Print a recovery command that works with the CLI in a fresh checkout.

## Capabilities

### New Capabilities

### Modified Capabilities

- `easy-quickstart` requires a fresh ticket after optional setup and a runnable recovery command.

## Impact

The quickstart CLI and end-to-end coverage change.
