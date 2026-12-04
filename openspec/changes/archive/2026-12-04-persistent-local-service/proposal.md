## Why

The local board needs to be available after the operator logs in without rerunning quickstart. Operators also need a predictable way to start, stop and remove a checkout installation.

## What Changes

- Offer a per-user macOS LaunchAgent from interactive checkout quickstart and expose the same installation through the CLI.
- Add checkout scripts for starting, stopping and uninstalling. Make the existing status command show which supervisor owns the server.
- Keep local data by default when uninstalling and preserve detached operation on other platforms.

## Capabilities

### New Capabilities

- `persistent-local-service` covers service installation, ownership, checkout lifecycle scripts and uninstall.

### Modified Capabilities

- `easy-quickstart` supports either a detached server or a launchd-managed server.
- `first-run-onboarding` offers the same service installation from the preference walkthrough on eligible Macs.

## Impact

The checkout scripts, Go lifecycle, macOS user launchd domain, quickstart docs, Claude Code quickstart command and first-run preference walkthrough are affected.
