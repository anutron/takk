## Why

People use the board in different lighting conditions and benefit from a choice of legible visual styles across the same web interface.

## What Changes

- Add eight complete visual styles and a System choice to the shared Settings registry, with the existing purple glass design, Prism, as the default.
- Show a visual preview for each choice in Settings and apply selections to the current page immediately.
- Apply the saved theme before first paint on all web pages, including first-run onboarding and embedded use.
- Let agents author, validate, install, and optionally activate a derived TOML theme through standalone MCP. Let owners preview, select, and delete custom themes in Settings or maintain the files directly.

## Capabilities

### New Capabilities

### Modified Capabilities

- `web-settings` gains a persisted appearance preference, a live picker, and owner-managed custom theme files.

## Impact

The change affects the shared configuration registry, page rendering, stylesheets, and Settings editor. Embedded hosts can configure the theme through additive Go options and controls. An Argus theme picker is a follow-up owned by Argus.
