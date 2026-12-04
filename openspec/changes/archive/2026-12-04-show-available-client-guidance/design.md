## Context

Quickstart finds the checkout relative to its executable. A CLI installed through Go may have no checkout beside it.

## Goals / Non-Goals

**Goals**

- Give users client setup instructions they can follow from their installation.

## Decisions

- Check for the plugin manifest before offering a local launch. Keep the marketplace command available.
- Point to the local Codex guide when present and the repository guide otherwise.

## Risks / Trade-offs

- The online guide requires access to the repository.
