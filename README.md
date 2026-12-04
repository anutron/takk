# takk

A decision board for long-running AI agents

## Local review

Run `make build`, then start `bin/takk serve`. The service listens at
`http://127.0.0.1:7337` by default, and `GET /healthz` returns 204 when it is running.

Use `takk token create -role human reviewer` to register a reviewer. A board
manager grants that principal membership on each board to review. With the
reviewer credential in `TAKK_TOKEN`, run `takk decide 1` to print a one-use
review URL for board 1. Pass additional board IDs to review them in one tab.
Open the link within 90 seconds.

See the [REST v1 contract](internal/api/README.md) for board setup, posting,
response batches, and replay.

## Connect an MCP client

Start the daemon with `takk serve`. For Streamable HTTP, use
`http://127.0.0.1:7337/mcp` (or the daemon's configured port) and send a board
token in the `Authorization: Bearer …` header. Use `takk token create --help`
for the principal and grant options.

For stdio, run `takk mcp` with the bearer token in `TAKK_TOKEN` and the same
port configuration as the daemon. The command forwards tool discovery and
calls to the local daemon.

Use `board_answers` with the cursor from `board_list` to check for feedback.
Pass `wait_seconds` to wait up to 30 seconds. Use `board_receipt` for full
feedback and `board_acknowledge` after handling a notice.
