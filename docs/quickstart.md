# Quickstart for the local Claude Code trial

Before loading the plugin into a real Claude Code session, move this
repository to `argus-foundry` or get approval in `#ai-help-desk` under
company policy. The commands below are for Aaron to run after that gate.

## 1. Build, initialize and serve

From the repository root in the first terminal, build the binary and set up
a fresh data directory and trial project. Use an unused port if 17337 is
already taken. Keep the same port and data directory in all three terminals.

```sh
make build
export TAKK_CHECKOUT="$PWD"
export PATH="$TAKK_CHECKOUT/bin:$PATH"
export TAKK_TRIAL="$(mktemp -d)"
export TAKK_DATA_DIR="$TAKK_TRIAL/data"
export TAKK_PORT=17337
unset TAKK_CONFIG TAKK_LISTEN_ADDRESS TAKK_TOKEN TAKK_TOKEN_FILE TAKK_AUTOSTART
mkdir "$TAKK_TRIAL/trial-project"
cd "$TAKK_TRIAL/trial-project"
takk init
printf 'Checkout: %s\nTrial: %s\n' "$TAKK_CHECKOUT" "$TAKK_TRIAL"
takk serve
```

Leave the server running in the foreground. In another terminal, confirm
that `curl -fsS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:17337/healthz`
prints `204`. The SQLite database is in `$TAKK_DATA_DIR/board.sqlite`.

## 2. Post a decision in Claude Code

In the second terminal, replace the first two paths with the values from
step 1. Launch a vanilla Claude Code session with the plugin loaded for
that session.

```sh
export TAKK_CHECKOUT='/absolute/path/to/takk'
export TAKK_TRIAL='/absolute/path/to/the/temp-directory'
export PATH="$TAKK_CHECKOUT/bin:$PATH"
export TAKK_DATA_DIR="$TAKK_TRIAL/data"
export TAKK_PORT=17337
unset TAKK_CONFIG TAKK_LISTEN_ADDRESS TAKK_TOKEN TAKK_TOKEN_FILE TAKK_AUTOSTART
cd "$TAKK_TRIAL/trial-project"
claude --plugin-dir "$TAKK_CHECKOUT/plugin"
```

Give Claude this prompt, then leave its composer empty after it finishes
posting.

> Use the board tools to post a decision titled “Choose a trial rollout.”
> Offer “Gradual rollout” and “Immediate rollout,” recommend the gradual
> option, and explain the tradeoff. Tell me the board ID and item ID after
> posting.

The band above the prompt should show one open item. Run `/board` to confirm
the decision appears, then close the pane before trying the idle wake.

## 3. Answer in Decide and watch the session wake

In the third terminal, set the same checkout, trial path and port as in
step 2. Replace `123` with the board ID Claude reported. These commands
create a local reviewer and grant it membership on that board.

```sh
export TAKK_CHECKOUT='/absolute/path/to/takk'
export TAKK_TRIAL='/absolute/path/to/the-temp-directory'
export PATH="$TAKK_CHECKOUT/bin:$PATH"
export TAKK_DATA_DIR="$TAKK_TRIAL/data"
export TAKK_PORT=17337
unset TAKK_CONFIG TAKK_LISTEN_ADDRESS TAKK_TOKEN TAKK_TOKEN_FILE
board_id=123
reviewer_token="$(takk token create -role human trial-reviewer)"
admin_token="$(takk token create -role administrator trial-admin)"
curl -fsS --request PUT \
  --header "Authorization: Bearer $admin_token" \
  --header 'Content-Type: application/json' \
  --data '{"allowed":true}' \
  "http://127.0.0.1:$TAKK_PORT/api/v1/boards/$board_id/members/trial-reviewer"
TAKK_TOKEN="$reviewer_token" takk decide "$board_id"
unset admin_token reviewer_token
```

Open the printed link in your browser within 90 seconds. Choose **Gradual
rollout**, add a note, and click **Submit**. In Claude Code, watch the open
count drop and the answered count appear while the answer is pending. With
the composer empty and the session idle, the mod submits a fixed hint.
Claude should pull the answer, read its receipt, and acknowledge it. The
answered count can clear quickly once Claude acknowledges the answer. A
second pull after acknowledgment should show no pending notice.

Stop the server with Ctrl+C in its terminal. If you restart the local
server, reuse the same data directory to see the board history.

## Manual trial checklist

- **Claude Code band and pane (3.1).** Check open and answered counts,
  `/board`, `/board deferred`, and `/board history` at regular and narrow
  terminal widths. Check that long rows remain readable and the pane exits
  cleanly.
- **Fresh Claude Code launch (3.2).** After the approval or repository
  transfer, verify tool discovery and the two board skills in a fresh
  session with `--plugin-dir`.
- **Claude Code wake, reload and coexistence (3.3).** Stage an answer while
  the composer has unsent text, while a dialog is open, and while a prompt
  is being typed or queued near the polling tick. Check that the mod
  preserves the draft and queue and wakes after Claude becomes idle. Claude
  has no atomic submit-if-idle operation, so use repeated trials around
  that timing boundary. Reload the plugin with an answer pending, stop and
  restart the service to verify reconnect and catch-up, and repeat alongside
  the Thanx managed plugin. Watch for duplicate wakes.
- **Browser Decide.** Repeat the headless checks in the operator's browser.
  Confirm custom kinds show their labels, generic fields and actions, and
  markup-like text displays literally. Edit one of two queued items from
  the agent before submitting and check that the valid answer succeeds
  while the conflicting draft keeps its note. Drop the response after the
  server accepts a batch and verify that retry recovers the same receipt.
- **Codex next-pull and turn-end (3.4).** Follow the
  [Codex setup](codex.md) in a manually launched session. Answer while Codex
  is idle and verify the next pull finds the notice. Repeat with the
  turn-end instruction or hook, inspect the receipt and acknowledge it,
  then confirm the next pull is empty.

## Automated checks

Run `make e2e` to build and exercise the CLI, REST and both MCP transports
using a temporary data directory. To include the browser checks, make
Playwright available to Node, install its Chromium with
`npx playwright install chromium` using that same installation, and run
`TAKK_E2E_BROWSER=1 make e2e`. Set `NODE_PATH` if Playwright is installed
outside the checkout, and set `PLAYWRIGHT_BROWSERS_PATH` to the absolute
browser cache path if it was installed outside the test's temporary home.
Alternatively set `TAKK_E2E_CHROMIUM` to an installed Chromium executable.
