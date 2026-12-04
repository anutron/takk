## Why

The standalone Decide page diverged from the page people already use in Argus. Porting the established page gives both installations the same review experience and keeps future page fixes portable.

## What changes

- Port the board rail, response cards, keyboard and touch navigation, phone action sheet, annotation tools, live updates and Aurora appearance from Argus Decide.
- Adapt the page to Takk’s scoped session, versioned board API, response receipts and configurable kinds. Preserve a generic renderer for custom kinds.
- Verify interaction and submission behavior on desktop and phone in Chromium.

## Capabilities

### New capabilities

None.

### Modified capabilities

- `decide-page` gains the Argus Decide review workflow while retaining Takk’s authorization, safe rendering and recoverable submissions.

## Impact

- The embedded Decide assets and their Go route registration.
- The existing Go and Node browser test harness.
