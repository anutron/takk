## Context

Human tickets record board IDs at issue time. Board metadata can change while the ticket or session is valid.

## Goals / Non-Goals

**Goals**

- Apply current visibility with the existing scope and membership checks.
- Keep the existing API and Go client shapes.

## Decisions

- Use the shared SQL board-access predicate so direct and collection operations evaluate visibility within the operation's transaction.
- Apply the visibility check to authenticated human credentials, including human bearer tokens. Privileged requests still check the target principal's membership for assignments, token issuance, and relayed operations.
- Check visibility when minting a human review ticket, including tickets minted by an administrator. Refuse exchange if the ticket has no boards that are still accessible.
- Keep the stored session scope intact. Visibility changes can then take effect in either direction.
- Keep the existing Decide roster refresh and hierarchy behavior. When a parent is absent from the roster, its visible children become roots.
- Preserve the existing out-of-scope errors. Item-ID routes return 404 and board-scoped routes return 403.

## Risks / Trade-offs

A board can be hidden between roster and item requests. Decide already handles forbidden item loads by excluding the board from its rendered snapshot.

A visible child's board metadata still contains its hidden parent's `parent_board_id`. The hidden parent contributes no row or counts to the rail.
