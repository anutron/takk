## MODIFIED Requirements

### Requirement: Local MCP transports

The daemon SHALL expose authenticated Streamable HTTP at `/mcp` on the shared loopback listener. The `mcp` subcommand SHALL expose the same tool definitions over stdio and forward tool calls to the running daemon. Explicit bearer credentials SHALL take precedence in this order: the product-prefixed `TOKEN` environment variable, the file named by the product-prefixed `TOKEN_FILE` variable, and the existing token file for the current directory's project. Setup errors SHALL be returned by tool calls. The installed plugin SHALL find the CLI after checkout quickstart from any working directory without environment overrides.

#### Scenario: A stdio agent posts an item

- **WHEN** A stdio client forwards an authorized post and an HTTP client lists that board
- **THEN** Both clients see the same persisted item and authorization rules

#### Scenario: The daemon starts after MCP

- **WHEN** The daemon is stopped when the stdio client connects
- **THEN** Tool discovery succeeds and a tool call directs the agent to run `./start.sh` or the quickstart skill
- **AND** A later call in the same stdio session can succeed after the daemon starts

#### Scenario: A plugin runs outside the checkout

- **WHEN** The installed plugin launches MCP from a different directory after checkout quickstart
- **THEN** It finds the built CLI even if that CLI is outside PATH

## ADDED Requirements

### Requirement: Automatic local project credential

For a working directory without an explicit or project credential, the stdio proxy SHALL register and reuse the default project agent in the verified loopback daemon's local database. It SHALL store the credential in a mode 0600 file under the user data directory. The project identifier SHALL use the same directory naming convention as `init` when possible and a stable directory-specific identifier for unusable basenames. If a registered quickstart reviewer is available, the new project's active board SHALL use the existing local review membership rules.

#### Scenario: An uninitialized project can post

- **WHEN** Quickstart has been run and a stdio client starts in an uninitialized project with no environment credential
- **THEN** Its post succeeds on the working directory's project board
- **AND** The project credential is stored privately outside the working directory

#### Scenario: An initialized session keeps its scope

- **WHEN** A client starts with an existing default project token or a named session credential
- **THEN** It uses that credential and its existing project and inbox
