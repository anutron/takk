## Why

First-time local review requires three terminals, manually issued credentials and a membership request. A single command should get the owner from a checkout to a working Decide page.

## What Changes

- Add a repeatable local quickstart, server status and graceful stop.
- Bootstrap the checkout credential and a human reviewer for the local project board.
- Offer a removable sample board and a session-only Claude launch command.

## Capabilities

### New Capabilities

- `easy-quickstart` covers local provisioning, lifecycle and onboarding.

### Modified Capabilities

- `decide-page` gains local owner review from CLI-managed credentials.

## Impact

The shell entry point, CLI, board service, local configuration and operator docs change. The browser uses the existing scoped ticket exchange.
