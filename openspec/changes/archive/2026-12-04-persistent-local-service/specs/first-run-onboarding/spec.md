## ADDED Requirements

### Requirement: Offer persistent service in preferences

On macOS, when a local board is eligible to install a LaunchAgent, onboarding SHALL offer to keep the board running after login after the Claude wake preference. The decision SHALL recommend Yes. Selecting Yes SHALL use the CLI service installation path after the answer commits. Selecting No SHALL leave the detached server running and continue the walkthrough.

#### Scenario: Keep the board running

- **WHEN** the operator answers Yes to the login service preference
- **THEN** the board records the answer and hands off to the launchd-managed server using the same data directory.

#### Scenario: Keep using the detached board

- **WHEN** the operator declines or the platform does not support the LaunchAgent
- **THEN** onboarding continues to the first-post action without installing a service.
