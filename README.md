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

## Hosted review

For a hosted single-user installation, set `listen_address` to the intended
interface IP in `config.toml` and supply `tls_cert_file` and `tls_key_file`.
Use an HTTPS hostname clients trust and verify that `/healthz` returns 204
over HTTPS. Start the service with the same data directory after restart.
Use `takk decide -origin https://boards.example 1` to mint a review link
against that service. Hosted MCP clients connect over Streamable HTTP.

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

## Claude Code plugin (local single-user trial)

The `plugin/` folder is a Claude Code plugin. It bundles the MCP server
configuration (`takk mcp` over stdio), the `board-usage` and `board-turn-check`
skills, and a board mod. The mod shows a band above the prompt with open and
answered counts, offers `/board`, and wakes an idle session when you answer.
Use `/board`, `/board deferred`, and `/board history` to open a read-only
item snapshot. Human responses use the scoped Decide review link.
Nothing here installs into your Claude configuration. Do not install this
plugin from a marketplace until the repository has moved to its permanent
home. For a trial, load it for one session from the checkout.

1. Build and put the binary on your `PATH`: `make build`, then copy
   `bin/takk` somewhere on it. The plugin launches `takk` by name.
2. Start the service: `takk serve` in a spare terminal. Check it with
   `curl -i http://127.0.0.1:7337/healthz` (204 means up).
3. In the project directory you will run Claude in, run `takk init`. It
   registers an agent for the project and writes its credential to
   `<data dir>/tokens/<project>.token` (mode 0600, outside your repository).
   The secret is never printed. Run it again to replace the credential.
4. Start Claude with the plugin loaded for this session only:
   `claude --plugin-dir /path/to/takk/plugin`.
5. Ask the agent to post a decision. Register a reviewer once with
   `takk token create -role human reviewer`, have a board manager grant it
   membership, then run `takk decide <board id>` with that credential in
   `TAKK_TOKEN` to get the review page link. Answer there.
6. Within a few seconds the band shows the answer, and an idle session is
   woken with a fixed hint to read it. A session without the mod picks the
   answer up at the end of its next turn through the `board-turn-check` skill.

### Session identity and credentials

One project is one agent principal (`agent-<project>`, session `default`) and
one board, using the service's default project ownership. The project name is
the project directory's name with anything but letters, digits, hyphens and
underscores replaced by hyphens, or whatever you pass to `takk init -project`.
Concurrent sessions can share the project board with separate inboxes. Run
`takk init -session <name>` for each and set `TAKK_TOKEN_FILE` to the path it
prints before launching that session. Use the same session name and file
when resuming. Sessions launched with the common project credential share
one registration and inbox.

The credential is found in this order, by both `takk mcp` and the mod:

1. `TAKK_TOKEN`, the token itself.
2. `TAKK_TOKEN_FILE`, a path to a file holding it.
3. The project file that `takk init` wrote under the data directory
   (`TAKK_DATA_DIR`, otherwise the user config directory plus `takk`).

Keep tokens out of tracked files. `takk init` never prints the secret and
writes only under the data directory.

### Starting the service from the mod

The mod does not start the service by default. Set `TAKK_AUTOSTART=1` in the
environment you launch Claude from, or run `/board start`, and the mod runs
`takk serve` as a child of the session if nothing answers on the health
endpoint. The child ends with the session, so use `takk serve` yourself when
boards should outlive it. `TAKK_PORT` moves the port the mod and proxy use,
matching the service's own port setting.

### Rename checklist

The product name lives in `internal/brand` and the Go module path. Everything
else derives from it or is listed below. After a rename, update these by
hand. The plugin drift test covers the manifest, MCP config, env lookups,
data path, registration state keys, and mod commands.

- `plugin/.claude-plugin/plugin.json`: `name`.
- `plugin/.mcp.json`: the server key and `command`.
- `plugin/hooks/connect.ts`: the `TAKK_*` variable names, and the data
  directory name in the token search path.
- `plugin/hooks/register.tsx`: the autostart variable and CLI command.
- `plugin/types/index.d.ts` and the `plugin: 'takk'` atoms in
  `plugin/hooks/register.tsx`: the state key.
- Any `claude --plugin-dir` and `takk` commands in this README and `docs/codex.md`.
- The bootstrap `cmd/takk` path and its references in the Makefile.

Skills, tool names and the wake hint stay generic and need no change.

### Checking the plugin

`claude plugin validate plugin`, `claude plugin test plugin` and
`npx --package typescript tsc -p plugin` check the mod. TypeScript needs
the current Claude build's bundled `plugin-authoring/types/claude-code.d.ts`
under `plugin/.claude-plugin/types/claude-code/index.d.ts`. That directory is
ignored by git.
`make build test vet` covers the command line tool and the files the plugin
depends on.
