## Context

Claude Code identifies the board server as `plugin_takk_takk` and evaluates its tools through the standard permission rules.

## Goals / Non-goals

Offer a persistent, server-specific approval once and preserve the operator's unrelated rules and Claude's permission precedence.

## Decisions

- Use `mcp__plugin_takk_takk__*` under `permissions.allow` in the Claude Code user settings. The [Claude Code MCP permission rules](https://code.claude.com/docs/en/permissions#mcp) document both plugin-scoped names and server-specific wildcards. User settings cover the installed plugin across projects. The manifest's command-scoped tool permissions cover individual commands only.
- Use the existing terminal confirmation flow for a checkout installation. A quickstart skill has no interactive stdin, so the skill asks in Claude and calls the CLI with the explicit answer.
- Keep a private receipt beside the user settings to remember a decline and identify a rule added by Takk. Serialize Takk changes and atomically write the merged JSON. If the exact permission already exists without a receipt, it belongs to the user.

## Risks / Trade-offs

Claude Code can apply more restrictive ask or deny rules. The setup respects those rules as well as managed settings. Headless setup can leave the permission pending until the user explicitly decides.
