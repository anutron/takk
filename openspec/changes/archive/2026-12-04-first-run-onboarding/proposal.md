## Why

Operators currently make setup choices before seeing Decide. Using the board for first run gives them a working example and lets them set preferences through the same cards they will use with agents.

## What changes

- Provide a question-free quickstart from Claude Code, a checkout, or the CLI.
- Seed a sample board and a pinned preference invitation. Walk through settings in order using ordinary cards.
- Guide optional puma-dev setup and confirm the first real agent post.

## Capabilities

### New capabilities

- `first-run-onboarding` handles setup decisions, service configuration, and automatic completion.

### Modified capabilities

- `easy-quickstart` moves interactive choices onto the board and adds the Claude Code entry point.

## Impact

CLI setup, local server configuration, board storage, Decide, the Claude plugin, and local documentation.
