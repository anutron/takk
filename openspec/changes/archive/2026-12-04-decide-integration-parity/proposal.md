## Why

Argus needs to serve Takk’s Decide page through its own origin while preserving the browser review workflow. Board integration metadata now supplies the hierarchy, session return link, and application-defined task fields the page needs.

## What Changes

- Match the shared board rail, task views, response workflow, tab hand-off, and compact phone controls.
- Verify review through a trusted same-path reverse proxy and prepare the v0.3.0 release checks.

## Capabilities

### New Capabilities

### Modified Capabilities

- `decide-page` gains integration-aware navigation, read-only tasks, and browser hand-off behavior.

## Impact

Decide assets, standalone launch, browser end-to-end tests, and release verification.
