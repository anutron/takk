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
