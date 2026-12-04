---
name: theme-authoring
description: Use when someone asks you to design, validate, install, or revise a visual theme for their board. Author themes through the standalone board MCP service.
---

# Author a board theme

Use the theme MCP tools for authoring and installation. Start with `theme_schema`. Its generated reference lists every current token, what it affects, its type and constraints, and the allowed system font stacks. Use `theme_list` to find installed themes and avoid overwriting one.

## Design and validate

1. Pick a built-in base that matches the requested density, type, and surface treatment.
2. Write a short TOML definition with a display `name`, the built-in ID in `extends`, and string values in `[tokens]`. Unset tokens inherit from the base.
3. Use hex colors, supported CSS length units, typed numeric values, and the named system font stacks returned by the schema. For a gradient, shadow, or other complex token, use `preset:<built-in>` to copy that token from a built-in. Arbitrary CSS, external fonts, and URLs are invalid.
4. Call `theme_validate` with the TOML. Correct errors and address contrast warnings before installing. Aim for WCAG AA at 4.5:1 for text and 3:1 for focus rings and other meaningful controls. Use 7:1 for body text when designing a high-contrast theme.

Example for a warm, quiet reading board:

```toml
name = "Reading room"
extends = "bookish"

[tokens]
bg = "#f4ecdb"
surface = "#fff8eb"
ink = "#38261c"
accent = "#754326"
accent-ink = "#754326"
body = "serif"
card-space = "24px 30px"
r-lg = "4px"
```

## Install and review

Call `theme_install` with the TOML and a stable lowercase file stem such as `reading-room`. Set `activate: true` when the user asked to use it immediately. Set `replace: true` only when they asked to revise that existing theme. Tell them the display name and where to find it in Settings. Ask them to look at their board and describe any details they want adjusted.
