# REST v1

JSON endpoints use the `/api/v1` prefix and `Authorization: Bearer <credential>`.
The service derives identity and grants from the credential on every request.
Send request objects with `Content-Type: application/json`. Protected responses
use `Cache-Control: no-store`. Errors are objects with `code` and `message`.

## Boards and kinds

| Method and path | Input and result |
| --- | --- |
| `GET /boards` | `after_id`, `limit`. Returns `{boards, next_id?}`. |
| `POST /boards/resolve` | `{}` resolves the caller's default or selected board. `{board_id}` resolves an explicit board. Returns the board. |
| `POST /boards` | `{name, select_for_session?}`. Returns the created board with status 201. |
| `GET /boards/{board}` | Returns the board's `id`, `name`, `mode`, and `owner`. |
| `PUT /boards/selection` | `{board_id}` changes the caller's session selection. Zero clears it. Returns 204. |
| `GET /boards/{board}/settings` | Returns `{kinds}`, the ordered list of enabled kind keys. |
| `PATCH /boards/{board}/settings` | `{kinds}` replaces the enabled kind keys and returns the updated settings. |
| `PUT /boards/{board}/members/{principal}` | `{allowed: true}` grants membership. False revokes it. Returns 204. |
| `GET /boards/{board}/kinds` | Returns `{kinds}` with the current enabled definitions, including purpose, fields, states, transitions, and display hints. |
| `POST /kinds` | Publishes a namespaced kind definition as a new immutable version. Returns the published definition with status 201. |

## Items and responses

| Method and path | Input and result |
| --- | --- |
| `GET /boards/{board}/items` | Optional `kind`, `state`, `include_closed`, `include_deferred`, `include_definitions`, `after_id`, and `limit`. Returns `{items, counts, cursor, next_id?, definitions?}`. |
| `POST /boards/{board}/items` | `{kind, subject, body, fields?, assignee?, actor?}`. Returns the created item with status 201. |
| `GET /items/{item}` | Returns the complete item, including its current `revision` and pinned `kind_version`. |
| `GET /items/{item}/kind` | Returns the pinned kind definition. |
| `PATCH /items/{item}` | `{expected_revision, subject?, body?, fields?, actor?}`. A null field value removes the field. Returns the updated item. |
| `PATCH /items/{item}/attention` | `{expected_revision, read}` marks read/unread, or `{expected_revision, deferred}` defers/restores. Returns the current item. |
| `POST /items/{item}/migration` | `{expected_revision, kind_version, fields?}` migrates an item to the selected version of its kind. Returns the updated item. |
| `POST /boards/{board}/responses` | `{actions: [...]}` submits 1–16 actions. Returns `{results}` in input order. |
| `GET /boards/{board}/receipts/{action}` | Recovers a receipt submitted by the caller, or one addressed to the caller when `author` is the submitting principal. |

List pages default to 50 items with a maximum of 100. Pass the returned
`next_id` as `after_id` to advance. When a board page is exactly full, the
next page can be empty. Item counts cover the whole board, including
`open`, `deferred`, `closed`, `unread`, and `by_kind` breakdowns. With
`include_definitions=true`, match each item's `kind` and `kind_version` to
a definition's `key` and `version` in that page.

Each batch action carries `action_id`, `item_id`, `expected_revision`, and
`action`, plus optional `choice`, `note`, `annotations`, and integration
`actor`. The action must match a transition in the item's pinned kind.
Reusing an accepted action ID with the exact payload returns the stored
receipt. A different payload with that ID conflicts. On uncertain delivery,
retry the original payload. On a definitive revision conflict, review the
current item before submitting a new action ID with its current revision.

An item edit with a stale revision returns HTTP 409. A response batch can
return HTTP 200 with mixed outcomes. Each accepted result includes a
`receipt`. Rejected results report `conflict`, `closed`, `forbidden`,
`not_found`, or `invalid`. Inspect each result by `action_id` and `item_id`.

## Replay and inbox

| Method and path | Input and result |
| --- | --- |
| `GET /events` | `board_id`, optional `cursor`, `limit`, and `wait_ms` (0–30,000). Returns `{events, cursor, more, resnapshot}`. |
| `GET /inbox` | `board_id` and optional `limit`. Returns `{notices}` for the authenticated recipient. |
| `POST /inbox/ack` | `{board_id, notice_ids}`. Returns `{acknowledged}` with the number newly acknowledged. |
| `POST /inbox/wake-claim` | `{board_id, notice_ids, claim, release?}`. Returns `{changed}` with the number claimed or released by this attempt. |

Start with a board item snapshot and pass its cursor to `/events`.
Process event IDs idempotently and continue from each returned cursor.
If `resnapshot` is true, fetch a fresh item snapshot. Use the inbox to recover
durable answers and comments, and acknowledge each notice after handling it.
The mod claims pending notices before a wake, and a claimed notice carries
`wake_claimed: true` until released or acknowledged. The claim is a unique
attempt identifier. Release it only if the hint definitely did not enter the
session.

## Sessions

| Method and path | Input and result |
| --- | --- |
| `POST /agent-sessions` | Unrestricted administrators supply `{principal_id, board_id, ttl_seconds}` for a registered agent. TTL is 1–86,400 seconds. Returns `{token, token_id, expires_at}` with status 201. |
| `POST /human-tickets` | A human supplies `{board_ids}` for up to 32 accessible boards. An unrestricted administrator additionally specifies a registered human's `principal_id`. Returns `{ticket}` with status 201. |
| `POST /human-sessions` | The page sends `{ticket}` with the same-origin `Origin` header. Exchange returns a board-scoped, HTTP-only cookie and `{principal_id, csrf, can_respond, expires_at}` with status 201. |
| `GET /human-sessions/current` | Returns the browser session metadata for the current cookie. |

The launch URL is `/decide#ticket=<ticket>`. An optional `board` or `item`
query parameter selects the initial view. The ticket expires after 90 seconds,
can be exchanged once, and is removed from the fragment before exchange.
The review session expires within eight hours and inherits the issuing
credential's earlier expiry or revocation. Cookie-authenticated mutations
require the same-origin `Origin` and `X-CSRF-Token` headers. Every board
operation still checks the reviewer's current membership and grants.
