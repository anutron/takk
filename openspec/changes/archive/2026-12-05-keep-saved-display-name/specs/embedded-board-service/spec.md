## MODIFIED Requirements

### Requirement: Administrator bootstrap

Bootstrap SHALL register an administrator and a named human principal, and return their identifiers and an administrator token for the caller to persist. When the host enables the Settings page and the owner has saved a display name there, bootstrap SHALL keep the saved name instead of the host-supplied name.

#### Scenario: Host restarts with its saved token

- **WHEN** bootstrap runs again for the same principals and supplies the saved token
- **THEN** it returns the same identifiers and token

#### Scenario: Host restarts after the owner renamed themselves

- **WHEN** the owner saved a display name in embedded Settings and the host bootstraps again with a different human name
- **THEN** the human principal keeps the saved display name
