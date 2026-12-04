## Why

A Decide session opened before Argus archives a board can still fetch and respond to that board. Archiving needs to take effect for already-open reviews.

## What Changes

- Enforce current board visibility for human credentials on every board operation.
- Remove hidden boards from Decide navigation and counts while keeping authorized visible children reachable.
- Preserve access for integrations and administrators within their existing permissions.

## Capabilities

### New Capabilities

### Modified Capabilities

- `board-integration` gains request-time rules for hidden board access.
- `decide-page` gains a navigation scenario for a board hidden during review.

## Impact

Board authorization, browser review, and the v0.6.0 release notes.
