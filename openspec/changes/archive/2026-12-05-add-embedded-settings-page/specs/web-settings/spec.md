## MODIFIED Requirements

### Requirement: The web interface supports a saved theme

The registry SHALL offer Prism, Sparse, Bookish, Springtime, Ink, Terminal, Afterglow, Brassworks, System, and available custom themes. Prism SHALL preserve the existing purple glass design and be the default when the setting is absent. The service SHALL persist the theme with its other settings per data directory and apply it across its web pages in standalone and embedded deployments. Embedded hosts SHALL be able to configure built-in and custom themes through additive Go controls and MAY mount the board's own Settings page.

#### Scenario: Open pages with a saved theme

- **WHEN** a browser opens a board, Decide, Settings, or a Settings page in first-run onboarding
- **THEN** the saved theme applies before first paint

#### Scenario: Follow system appearance

- **WHEN** System is active and the browser's preferred color scheme changes
- **THEN** the current page updates between the light Sparse theme and the dark Prism theme without a reload

## ADDED Requirements

### Requirement: Embedded hosts can mount the board's Settings page

An embedded host SHALL be able to opt in to the Settings page, its assets and the settings API on the embedded handler. The page SHALL store its values in the board's own configuration file in the host's data directory. It SHALL show only the theme and the live board defaults: default board mode, default board name, board overrides, item kinds and event retention. It SHALL NOT show or accept the board address, login service, idle-session wake, namespace, listen address, port or TLS files. Only the human principal the host names as owner SHALL read or change settings, through the existing browser session, origin and CSRF checks. Page assets SHALL use root-relative paths so a reverse proxy can serve them.

#### Scenario: Open Settings in an embedded board

- **WHEN** the host enables the Settings page and its owner opens Decide
- **THEN** Decide links to Settings and the page and its assets load from the embedded handler
- **AND** the page lists the theme and live board defaults without the standalone-only settings

#### Scenario: Reject an embedded write without an owner session

- **WHEN** a client without the owner's browser session, or without a valid origin and CSRF token, changes embedded settings
- **THEN** the API denies the request and the configuration file stays unchanged

#### Scenario: Apply saved board defaults

- **WHEN** the owner saves a board default in embedded Settings and the host later restarts with different startup defaults
- **THEN** the running service uses the saved value

#### Scenario: Reject a standalone-only setting

- **WHEN** an embedded settings write includes a hidden setting such as the port
- **THEN** the API rejects it as invalid and saves nothing

### Requirement: Embedded hosts can add host-owned settings

An embedded host MAY supply a backend that adds fields to the Settings page. Host field keys SHALL start with `host.`. The board SHALL route those keys to the host backend and SHALL save its own keys only if the host accepts its update. A host validation error SHALL be returned as invalid input with the host's message. A host restart message SHALL appear in the restart notice when a host field has a pending restart.

#### Scenario: Save a host field

- **WHEN** the owner changes a host field and a board field in one save
- **THEN** the host backend receives only the host key and the board saves its own key

#### Scenario: Host rejects a value

- **WHEN** the host backend rejects its update
- **THEN** the API returns the host's message as invalid input and the board saves nothing
