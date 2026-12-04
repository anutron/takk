## Context

Quickstart and explicit initialization both register a project agent and write its mode 0600 token under the user data directory. Each named session has its own principal and durable wake claims. A checkout quickstart also builds a CLI that may live outside the installed plugin's PATH.

## Goals / Non-goals

Make the tools visible immediately and make the first call work from any directory after local setup. Keep the existing board ownership and session identities.

## Decisions

- Reuse the initialization flow to register the default agent for an uninitialized working directory. A shared quickstart token would carry the original project's identity and inbox and could send posts to the wrong board. Auto-registration keeps project and session routing with the existing authorization layer. Use a stable hash of the absolute directory path when the base name cannot form a project identifier.
- Provision only when the loopback server identifies itself as the instance recorded in the user data directory. Reuse the existing credential writer and its lock so simultaneous calls converge on one token. If quickstart registered a local reviewer, use the existing membership operation to make the new board visible in Decide while honoring explicit membership denials.
- Serve the normal tool schemas locally and connect to the daemon on each tool call. Recover automatically when the server starts. Never retry a tool call that may have reached the daemon, since it may have posted an item already.
- Record the checkout CLI path privately during quickstart so a separately installed plugin can find the binary. The launcher also supports existing installations on PATH and in the Go binary directory.

## Risks / Trade-offs

Per-call connections add a local initialization round trip. This keeps setup and connection failures confined to individual calls, and the next call can use a newly started daemon or a rotated token.
