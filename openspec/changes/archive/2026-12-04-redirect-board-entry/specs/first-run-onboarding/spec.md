## MODIFIED Requirements

### Requirement: Local and proxied origins

The address decision SHALL offer only Lazy localhost (`http://takk.localhost:7337`) and Sexy domain (`https://takk.board`). Choosing the domain SHALL write the listener port to the user-owned puma-dev mapping and post one todo for each missing prerequisite. Each todo SHALL show its exact command on its own copyable line. The system SHALL poll each prerequisite independently and automatically resolve its todo when the check passes. The next preference card SHALL appear while the address setup is pending. The server SHALL never execute sudo or edit system resolvers or launch agents. A static note SHALL warn if the ending appears on the IANA root list. After all prerequisite checks pass and the HTTPS health endpoint confirms the current listener, the system SHALL post an FYI linking to `https://takk.board` and activate the preferred address for links and the plugin. The plugin's board pane SHALL show its configured origin as a browser entry address. Browser origin and cookie checks SHALL continue to support the loopback address and both local hostnames.

#### Scenario: Only missing steps become todos

- **WHEN** the operator selects Sexy domain
- **THEN** the system posts “Install puma-dev” with `brew install puma-dev` only if the binary is absent.
- **AND** it posts “Let puma-dev answer for .board” with `sudo puma-dev -setup -d test:board` only if the board resolver is missing, using `test` when no other endings are configured and retaining any existing endings.
- **AND** it posts “Restart puma-dev with .board added” with `puma-dev -install -d test:board` only if the launch agent lacks `board`, likewise retaining any existing endings.
- **AND** the next preference decision is available immediately.

#### Scenario: Existing puma-dev installation handles test

- **WHEN** puma-dev is installed with `-d test` alone and the board resolver is missing
- **THEN** setup posts the resolver and launch todos with `test:board` in their respective commands.

#### Scenario: Checks close todos independently

- **WHEN** the binary appears, `/etc/resolver/board` appears, or the launch agent includes `board`
- **THEN** the corresponding todo resolves without waiting for the other checks or HTTPS.

#### Scenario: HTTPS activation waits for local setup

- **WHEN** all prerequisite checks have passed, including when there were no todos to post, and the HTTPS health check confirms the current listener
- **THEN** a short FYI links to the new address, and fresh review links and the plugin's board pane use it.
