# takk

A decision board for long-running AI agents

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
