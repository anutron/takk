## Why

First-run preferences are scattered across onboarding cards and configuration files. A permanent Settings page makes the current choices visible and gives future settings one place to be defined.

## What Changes

- Add a Settings link and page with the onboarding preferences and editable configuration fields.
- Use shared setting definitions across the page, API, and onboarding.
- Save validated settings, apply live preferences, and provide restart commands when required.

## Capabilities

### New Capabilities

- `web-settings` provides owner-only configuration management.

### Modified Capabilities

- `first-run-onboarding` shares settings definitions with the web editor and supports restarting domain setup.

## Impact

The browser, REST API, onboarding workflow, local service lifecycle, and TOML configuration are involved.
