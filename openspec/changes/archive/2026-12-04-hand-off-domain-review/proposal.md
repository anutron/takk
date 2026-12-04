## Why

Opening the new domain from the setup completion FYI lands on an unavailable session. The reviewer already signed in to localhost and can continue with the same board access.

## What Changes

- Open the verified HTTPS address directly from the completion FYI with a fresh one-use link.
- Keep terminal recovery available when the original session or new address is unavailable.

## Capabilities

### New Capabilities

### Modified Capabilities

- `decide-page` adds a user-initiated transfer of a local review session to the confirmed HTTPS address.

## Impact

Browser review, local daemon routing and the human ticket database.
