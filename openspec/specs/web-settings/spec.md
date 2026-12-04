# web-settings Specification

## Purpose

Give the local owner one place to find and manage board and server preferences. Share setting definitions across the editor, API, and onboarding.
## Requirements
### Requirement: Settings are discoverable and extensible

The Decide header SHALL link to a responsive settings editor at `/settings`. A shared typed registry SHALL describe setting keys, labels, descriptions, types, choices, defaults, validation, apply behavior, and restart requirements.

#### Scenario: Edit existing settings

- **WHEN** the owner opens Settings from Decide
- **THEN** the page lists the address, default board mode, board name and namespace, overrides, kinds, idle-session wake, login service, listen address, port, event retention, and TLS file paths
- **AND** settings backed by launchd show actual installation state where supported

### Requirement: Settings are restricted to the owner

The settings API SHALL require an owner browser session. Settings writes SHALL also pass the existing origin and CSRF checks.

#### Scenario: Reject unauthorized requests

- **WHEN** an unauthenticated or non-owner client requests settings or a write fails the origin or CSRF check
- **THEN** the API denies the request and configuration stays unchanged

### Requirement: Settings are validated, saved, and applied

The service SHALL validate updates before writing TOML, preserve unrelated keys and comments where practical, and apply preferences live where possible. The editor SHALL display an exact restart command for changes that require a restart.

#### Scenario: Save and reopen

- **WHEN** the owner changes a live board default in Chromium and reloads the page
- **THEN** the edit appears in the page and is reflected in the persisted configuration and running defaults

#### Scenario: Save a restart-only preference

- **WHEN** the owner saves a valid listener change
- **THEN** the running listener continues serving and the editor shows the command to restart it

#### Scenario: Change login service state

- **WHEN** the owner enables or disables the login service
- **THEN** the existing CLI service lifecycle installs or uninstalls the launchd job

### Requirement: The web interface supports a saved theme

The registry SHALL offer Prism, Sparse, Bookish, Springtime, Ink, Terminal, Afterglow, Brassworks, System, and available custom themes. Prism SHALL preserve the existing purple glass design and be the default when the setting is absent. The service SHALL persist the theme with its other settings per data directory and apply it across its web pages in standalone and embedded deployments. Embedded hosts SHALL be able to configure built-in and custom themes through additive Go controls and SHALL continue to own their Settings surface.

#### Scenario: Open pages with a saved theme

- **WHEN** a browser opens a board, Decide, Settings, or a Settings page in first-run onboarding
- **THEN** the saved theme applies before first paint

#### Scenario: Follow system appearance

- **WHEN** System is active and the browser's preferred color scheme changes
- **THEN** the current page updates between the light Sparse theme and the dark Prism theme without a reload

### Requirement: Settings provides an instant theme preview

The Settings editor SHALL show labelled swatches for every choice, preview the selected theme without a reload, and save the choice through the shared settings API.

#### Scenario: Preview and save a palette

- **WHEN** the owner selects a palette in Settings
- **THEN** the page immediately previews it
- **AND** saving the form persists the choice across reloads and service restarts

### Requirement: Themes define complete visual styles

Each theme SHALL define the full set of semantic CSS tokens for color, typography, spacing, shape, shadows, and blur. Body and component text SHALL meet WCAG AA contrast. Ink SHALL meet AAA contrast for body text and provide prominent focus indicators. The themes SHALL use local fonts and keep pages usable on phone widths.

Afterglow SHALL use neon magenta and cyan, chamfered edges, display typography and restrained glow. Brassworks SHALL use walnut surroundings, aged parchment surfaces, brass and copper controls, riveted double rules and slab or serif headings.

#### Scenario: Browse colored elements in a palette

- **WHEN** a browser renders decision options, kind chips, unread markers, buttons, inputs, code, or empty and demo states
- **THEN** the elements use their palette colors for content, surfaces, and focus indicators

### Requirement: Owners can create and manage derived visual themes

Each custom theme SHALL be a TOML file under the data directory's `themes/` folder with a name, a built-in base, and a sparse token table. Unset tokens SHALL inherit from the base. Standalone Settings SHALL let the owner preview, select, and delete a custom theme, and SHALL provide a copyable prompt for agent authoring. Settings SHALL show a non-blocking AA contrast warning when the saved theme fails the contrast check.

#### Scenario: Select a custom theme

- **WHEN** the owner chooses an installed custom theme in Settings
- **THEN** the page immediately previews its inherited and overridden styles
- **AND** saving the form sets it as the service's theme

#### Scenario: Edit or repair a custom theme on disk

- **WHEN** the owner edits a custom theme file outside the app and reloads
- **THEN** valid values render with the inherited tokens
- **AND** an invalid theme is listed with the validation error and uses its base style

### Requirement: Custom style input is validated before rendering

The service SHALL validate every token override against its type, reject CSS injection and unknown tokens, and emit only validated style declarations. Browser deletion SHALL require the existing owner, origin and CSRF checks.

#### Scenario: Reject an unsafe override

- **WHEN** a request or file includes a token whose value could escape its CSS declaration or load an external resource
- **THEN** the unsafe style is never rendered
- **AND** a request to store the override is rejected without modifying the previous file

### Requirement: Agents can author themes through standalone MCP

The plugin SHALL provide a theme authoring skill and standalone MCP SHALL expose `theme_schema`, `theme_validate`, `theme_install`, and `theme_list`. The schema SHALL come from the same token registry the service validates against. Validation SHALL report errors and contrast warnings without writing. Installation SHALL require an authorized author, refuse to overwrite unless explicitly requested, and optionally activate the theme using the same persisted setting as Settings.

#### Scenario: Install and activate a theme from a prompt

- **WHEN** an authorized agent validates and installs a derived theme with activation enabled
- **THEN** the service stores the TOML theme under its data directory and updates the registry preference
- **AND** the installed theme appears in Settings and renders on the next page load
