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
