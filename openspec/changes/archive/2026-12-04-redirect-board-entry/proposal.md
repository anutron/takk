## Why

The local setup walkthrough announces the board origin, but opening that address returns a 404. The origin should lead to the same review shell as the canonical board URL.

## What Changes

- Redirect `/` and `/decide/` to `/decide` for GET and HEAD, preserving the query string.
- Verify the advertised board addresses and the onboarding completion link.

## Capabilities

### New Capabilities

### Modified Capabilities

- `decide-page` gains canonical redirects for the two browser entry URLs.
- `first-run-onboarding` specifies the completion FYI link and the address shown in the plugin's board pane.

## Impact

Go HTTP routing, browser entry tests, and local setup documentation.
