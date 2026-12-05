## ADDED Requirements

### Requirement: Embedded Settings owns the display name

The embedded Settings page SHALL show the owner's display name. Saving it SHALL store the name in the board's own configuration file and SHALL update the owner's display name immediately. The name SHALL be required and at most 256 bytes.

#### Scenario: Change the display name

- **WHEN** the owner saves a new display name in embedded Settings
- **THEN** the page shows the new name and the owner's responses use it without a restart

#### Scenario: Reject a blank display name

- **WHEN** the owner saves a blank display name
- **THEN** the API rejects it as invalid and saves nothing
