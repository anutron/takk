## MODIFIED Requirements

### Requirement: Embedded board server

The module SHALL expose an HTTP handler for REST, MCP, Decide assets and health, and a method to close its database. Embedded servers SHALL leave the root path unregistered by default and SHALL start without standalone lifecycle files or onboarding. Embedded servers SHALL mount the Settings page only when the host enables it.

#### Scenario: Host mounts the board server

- **WHEN** a host opens an embedded instance in a fresh directory
- **THEN** the existing board routes are available and the root returns 404 unless the host enables the redirect
- **AND** Decide only links to settings when a Settings page is mounted
- **AND** the host can shut down HTTP and close the instance

#### Scenario: Host enables the Settings page

- **WHEN** a host opens an embedded instance with the Settings page enabled
- **THEN** `/settings` and its assets are served and Decide links to Settings
