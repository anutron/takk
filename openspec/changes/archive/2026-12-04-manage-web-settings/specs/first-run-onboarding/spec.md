## ADDED Requirements

### Requirement: Onboarding and Settings share preferences

Onboarding SHALL obtain choice metadata and apply shared preferences using the same setting definitions as the Settings page where applicable.

#### Scenario: Set up the domain after onboarding

- **WHEN** the owner switches from Lazy localhost to Sexy domain in Settings
- **THEN** the server starts the existing puma-dev checks and posts the required setup todos on the setup board
- **AND** the domain becomes the review origin once the HTTPS probe confirms the running server
- **AND** Settings offers the existing one-click review handoff to the verified domain
