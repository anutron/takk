## MODIFIED Requirements

### Requirement: Optional demo and browser

Quickstart SHALL create a dedicated demo board by default with one explanatory decision, FYI, action and todo. The decision SHALL have options and a recommendation. The demo SHALL be removable through `demo --reset`. Quickstart SHALL open `/decide` with a fresh ticket or print the URL if disabled or unavailable. It SHALL issue the ticket after the login service prompt and any requested plugin installation have finished. Quickstart SHALL print a recovery command that uses the running CLI's executable path when printing the review URL.

#### Scenario: Headless non-interactive setup

- **WHEN** setup runs without a terminal and with `--no-browser`
- **THEN** setup provisions without prompts and prints a one-use review URL and a recovery command that works without adding the CLI to PATH.

#### Scenario: Pause at a login service prompt

- **WHEN** the operator leaves the login service prompt open past the ticket lifetime
- **THEN** the browser can still use the link issued when quickstart resumes.

#### Scenario: Install the Claude plugin

- **WHEN** quickstart performs an optional plugin installation
- **THEN** it issues the review link after the install attempt completes.

#### Scenario: Opt out of the demo

- **WHEN** the operator uses `--no-demo`
- **THEN** setup skips demo creation and opens or prints review for their project board and onboarding.
