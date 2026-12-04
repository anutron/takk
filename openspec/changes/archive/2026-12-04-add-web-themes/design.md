## Context

The embedded and standalone services use the same browser handlers. Standalone Settings and onboarding share a typed registry and the service saves preferences in the data directory's configuration. Embedded hosts own their Settings surfaces.

## Goals / Non-Goals

**Goals**

- Preserve the existing Prism appearance by default.
- Provide eight visually distinct and accessible styles on every browser surface.
- Apply saved preferences before first paint and allow instant preview.
- Let an agent create and install a derived theme from a user's description.

**Non-goals**

- Per-browser preference storage and an Argus theme picker.

## Decisions

- Add the theme as a validated registry choice and use the existing settings save path. Render the active value on the HTML root, so navigation and refresh use the server's current value.
- Share semantic CSS custom properties for color, typography, spacing, shape, shadows, and blur across pages. Resolve System from the browser media query before styles render, and reuse the same Sparse and Prism rules as the preference changes. Use system font stacks for offline and embedded rendering.
- Give embedded hosts an optional startup preference and Go controls for reading and persisting the registry value, without adding browser Settings routes to embedded hosts.
- Use labelled palette swatches in the existing form. Choosing a swatch previews the palette immediately. The form's Save action persists it, and leaving the page before saving discards the preview.
- Identify custom themes by a stable filename stem and store the display name, built-in base, and sparse token overrides under the data directory's `themes/` folder. Settings lists custom themes as registry choices, offers a copyable authoring prompt, and uses the owner-only Settings authorization for deletion.
- Support typed colors, lengths, numeric values, and named safe system font stacks. Tokens such as gradients and shadows also accept presets from built-in themes. Serialize validated overrides as an external stylesheet and use the same registry selection in embedded deployments. An invalid file's readable base remains its fallback, or Prism when the base cannot be read.
- Reuse the validator and contrast checks in standalone MCP, with an authoring skill that discovers the current token reference through `theme_schema`. Activation uses the same serialized preference update as Settings. Embedded hosts keep custom file rendering without mounting standalone theme tools.

## Risks / Trade-offs

- Individual state colors can lose contrast on a new surface. Audit foreground and background pairs and cover visual token completeness in tests. Ink meets AAA for body text and uses prominent focus rings.
- Typographic and density changes can cause narrow layouts to overflow. Exercise each style at phone width.
- A missed page entry point could display the wrong first paint. Cover every HTML handler and exercise the shared rendering path in embedded use.
