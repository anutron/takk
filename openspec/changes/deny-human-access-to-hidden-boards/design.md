## Context

Human tickets record board IDs at issue time. Board metadata can change while the ticket or session is valid.

## Goals / Non-Goals

**Goals**

- Apply current visibility with the existing scope and membership checks.
- Keep the existing API and Go client shapes.

## Decisions

- Use the shared SQL board-access predicate so direct and collection operations evaluate visibility within the operation's transaction.
- Keep the stored session scope intact. Visibility changes can then take effect in either direction.
- Keep the existing Decide roster refresh and hierarchy behavior. When a parent is absent from the roster, its visible children become roots.

## Risks / Trade-offs

A board can be hidden between roster and item requests. Decide already handles forbidden item loads by excluding the board from its rendered snapshot.
