## Why

The repository has moved to an approved Claude Code plugin source. Quickstart can now offer a persistent install, and the Decide header needs to reflect the boards available in the rail.

## What changes

- **BREAKING** Use the new GitHub owner in the Go module path and source references.
- Offer persistent Claude Code installation with explicit consent and retain the one-session launch command.
- Show the number of selectable boards alongside the number of queued responses.

## Capabilities

### New capabilities

None.

### Modified capabilities

- `easy-quickstart` offers and checks persistent Claude Code installation.
- `decide-page` defines the two header totals.

## Impact

Go import paths, Claude Code marketplace metadata, quickstart, Decide and browser and CLI checks.
