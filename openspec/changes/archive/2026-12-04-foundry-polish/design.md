## Context

The new GitHub owner can host the plugin marketplace alongside the existing plugin directory. Decide's queue also tracks the subset of boards represented in a pending submission.

## Goals / non-goals

Make the existing optional plugin offer install at user scope. Make the header match selectable navigation and keep the queue summary scoped to its responses.

## Decisions

- Register the GitHub marketplace and install its in-repo plugin through Claude Code's `plugin install --marketplace` command. Use its JSON plugin list to detect an existing installation.
- Keep the plugin launch commands tied to the quickstart binary directory, data directory and port. The one-session command also points at the checkout's plugin directory.
- Count selectable rail boards in the header. Count queued responses independently and retain the number of affected boards in the queue description.

## Risks / trade-offs

The combined install command requires Claude Code v2.1.292 or newer. A failed install leaves the local service ready for review and the one-session launch command available.
