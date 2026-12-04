# first-run-onboarding Specification

## Purpose
TBD - created by archiving change first-run-onboarding. Update Purpose after archive.
## Requirements
### Requirement: Pinned setup invitation

First run SHALL show a sample board and a pinned decision titled “Set up your preferences now?” with exactly Yes and Hell yes. Deferral SHALL preserve the defaults and leave the walkthrough available when restored. Decide SHALL reuse its normal cards and show a gentle nudge in its whole-page empty state.

#### Scenario: Begin or defer

- **WHEN** the operator answers Yes or Hell yes
- **THEN** Decide shows the address decision.
- **WHEN** the operator defers the invitation
- **THEN** provisioning remains usable with defaults.

### Requirement: Sequential preferences

The system SHALL present address, default board routing (project, session, named), board override, enabled and custom item kinds, and idle Claude wake in that order. Each card SHALL explain the setting, identify its current default and recommend an option. The next decision SHALL appear after the last answer. The system SHALL persist preferences to config.toml and apply settings live where possible.

#### Scenario: Answer a preference

- **WHEN** the operator submits a valid choice
- **THEN** the preference is persisted and the next card appears.

### Requirement: Local and proxied origins

The address decision SHALL offer only Lazy localhost (`http://takk.localhost:7337`) and Sexy domain (`https://takk.board`). Choosing the domain SHALL write the listener port to the user-owned puma-dev mapping, inspect the launch agent's configured endings and check for the board resolver. If needed, an action SHALL include the install and setup commands, retaining existing endings, and a static note SHALL warn if the ending appears on the IANA root list. The server SHALL never execute sudo or edit system resolvers or launch agents. It SHALL poll the HTTPS health endpoint and resolve the action and activate the preferred address for links and the plugin on success. Browser origin and cookie checks SHALL continue to support the loopback address and both local hostnames.

#### Scenario: Existing puma-dev installation handles test

- **WHEN** the operator selects Sexy domain and puma-dev is installed with `-d test` alone
- **THEN** the action shows `sudo puma-dev -setup -d test:board` and `puma-dev -install -d test:board`.
- **AND** a successful HTTPS health check resolves the action automatically.

### Requirement: Confirm the first agent post

The walkthrough SHALL finish with an action titled “Open Claude and ask it to add something to your board.” and offer a copyable example prompt. The system SHALL resolve the action and show a short completion FYI when an agent posts a real item after the action appears. Demo and system posts SHALL never count.

#### Scenario: Claude posts the first real item

- **WHEN** an agent posts an item after the final action appears
- **THEN** the final action resolves and the completion FYI appears.

### Requirement: Offer persistent service in preferences

On macOS, when a local board is eligible to install a LaunchAgent, onboarding SHALL offer to keep the board running after login after the Claude wake preference. The decision SHALL recommend Yes. Selecting Yes SHALL use the CLI service installation path after the answer commits. Selecting No SHALL leave the detached server running and continue the walkthrough.

#### Scenario: Keep the board running

- **WHEN** the operator answers Yes to the login service preference
- **THEN** the board records the answer and hands off to the launchd-managed server using the same data directory.

#### Scenario: Keep using the detached board

- **WHEN** the operator declines or the platform does not support the LaunchAgent
- **THEN** onboarding continues to the first-post action without installing a service.
