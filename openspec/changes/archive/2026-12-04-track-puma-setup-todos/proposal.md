## Why

The HTTPS setup action bundles commands even when some work is already complete. Operators need a copyable command for each step their Mac still needs and feedback as each step completes.

## What changes

- Post one todo per missing puma-dev setup step and close it when its own local check passes.
- Keep the preference walkthrough moving while setup runs. Announce the HTTPS address after all local checks and the HTTPS health check pass.

## Capabilities

### New capabilities

None.

### Modified capabilities

- `first-run-onboarding` updates how the Sexy domain choice tracks work and confirms the address.

## Impact

The Go setup watcher, the onboarding board, and the browser walkthrough are affected.
