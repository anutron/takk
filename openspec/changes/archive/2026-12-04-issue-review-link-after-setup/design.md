## Context

Provisioning currently returns a link before quickstart can offer the login service or install the plugin.

## Goals / Non-Goals

**Goals**

- Preserve the ticket's full lifetime when quickstart opens or prints it.

## Decisions

- Return the board scope and focus from provisioning. Reopen the database and mint through the existing local review helper after optional setup so the operation uses the current server and review origin.
- Use the current executable path in the recovery command so it works from a checkout without a PATH change.

## Risks / Trade-offs

- The service can stop during the prompt. The existing local review check reports when a server is unavailable.
