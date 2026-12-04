## Context

Quickstart already starts one local server using a data-directory lock and an authenticated runtime record. First-run onboarding provisions the board through the same CLI.

## Goals / Non-Goals

- Add a per-user macOS service and preserve the shared local lifecycle on all supported platforms.
- Keep the existing database, review links and preferences through a supervisor handoff.

## Decisions

- Derive the service label from the brand. Write the user's plist with an absolute binary and data directory, explicit application configuration and logs in the data directory. Try the GUI domain before the user domain when appropriate.
- Serialize local lifecycle operations and consult launchd before detached startup. Keep the runtime record for readiness and URL discovery, and use launchd to stop its job so KeepAlive cannot restart it.
- Offer persistence after setup in the checkout script. The direct CLI and Claude Code provisioning path stay question-free. The shell prompt defaults to declining, and unattended setup uses the same default.
- Offer a recommended Yes choice after the wake preference when a Mac can install the service. After the answer is committed, a separate CLI process performs the same installation so the board server can shut down gracefully during handoff.
- Track persistent plugin installation performed by quickstart so uninstall can remove that user-scoped installation. Require affirmative data deletion consent.

## Risks / Trade-offs

- The user service label identifies one installation. An operation targeting another data directory must preserve the installed service and its files.
- If launchd cannot load the job, surface the error and keep the detached server available when the service did not take ownership.
