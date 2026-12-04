## Context

Event writes already update a durable per-board head in the write transaction. Item lists currently page by ID and compute whole-board counts, so a small page alone does not bound refresh work.

## Goals / Non-goals

**Goals**

- Give callers an opaque cursor that they can capture before reading snapshots and use to follow the same event scope.
- Retrieve a bounded page of terminal items sorted by exact finish time, including existing and imported history.

**Non-goals**

- Changes to the TUI or to the existing list and event defaults.

## Decisions

- Use `GET /api/v1/events/head` with the same optional `board_id` as `GET /api/v1/events`. Read board heads and cross-board retention metadata together in the same authorized transaction. Respond with `cursor` and expose it through the Go client.
- Use `order=recent_terminal` on the board items collection. This mode selects terminal items and accepts `kind`, `exclude_kind`, `state`, and `limit`. Return the existing event `cursor` and an opaque `next_page_cursor` for `page_cursor`. This mode omits whole-board counts. Preserve the current ascending list and its `after_id` in the default mode.
- Use the terminal item's `updated_at` as the finish time because the terminal transition sets it and subsequent terminal edits are rejected. Imports supply this time. Normalize offsets and fractional precision in SQLite and seek by finish time and descending item ID using partial indexes.

## Risks / Trade-offs

- Capture the event head before collecting snapshots so writes after the head are available from the feed even if a snapshot also observes them.
- Terminal history pagination reflects the data visible at each request. A later finish may sort ahead of an existing cursor and appear after the next refresh. A backward clock step can place a newly finished item below an issued cursor.
