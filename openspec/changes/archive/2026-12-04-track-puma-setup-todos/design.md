## Context

First-run onboarding already polls the board and activates the preferred origin after an instance-specific health check. Its single address action currently doubles as persistent state for the pending health check.

## Goals / Non-goals

Track each prerequisite independently, preserve existing puma-dev endings, and keep later preference cards available while the address setup runs. The operator runs the displayed commands.

## Decisions

- Track the pending origin separately from individual cards so a machine with all prerequisites still waits for the matching HTTPS listener.
- Reuse the existing board command presentation and pin onboarding todos to a preset version that supports a command field.
- Replace a pending address action created by the previous release with any todos that are still needed. Leave confirmed addresses active.
- Check the standard Homebrew prefixes as well as PATH so the macOS login service can detect puma-dev after installation.

## Risks / trade-offs

- Retrying or restarting midway could duplicate setup cards. Store the posted card IDs in the transaction that creates the cards and use the existing board response flow when checks pass.
