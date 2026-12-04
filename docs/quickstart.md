# Quickstart

Run this from the checkout on macOS or Linux with Go installed.

```sh
./quickstart.sh
```

Quickstart builds the CLI, creates or reuses the local data and preferences,
registers the current project and a human reviewer, and waits for the
background server at `http://127.0.0.1:7337`. Accept the demo to open a sample
decision, FYI, action and todo in Decide. If the browser is unavailable,
quickstart prints a one-use link. Open it within 90 seconds. Rerunning
quickstart gives you a fresh link and reuses the existing server and demo.

## Preferences and server commands

Quickstart prints the path to `config.toml`. Set `board.mode` to `project`,
`session` or `named`. For named mode, also set `board.name`. Use
`board.allow_override` to control manual board selection, `kinds` to set
enabled item kinds and `port` to change the local listener port. Stop the
server and rerun quickstart to apply changes.

```sh
bin/takk status
bin/takk stop
./quickstart.sh
bin/takk demo --reset
```

The data directory holds the detached server's `server.log`, its
`server.pid` runtime record, the private credential files and
`board.sqlite`. Use `--data-dir /path/to/data` consistently on quickstart,
status, stop and demo commands to work with a separate installation. For
`takk decide BOARD_ID` or the MCP proxy, set `TAKK_DATA_DIR` to that same
directory.

For a headless run, use `./quickstart.sh --yes --no-browser`. Non-interactive
runs create the demo and decline the Claude plugin offer by default. Add
`--no-demo` to open the project board directly.

## Try the Claude Code plugin

With Claude Code 2.1.292 or later, accept the optional prompt or pass
`--install-plugin` to install the plugin at user scope. Quickstart shows
the command before prompting and defaults to No. It also skips installation
if Claude Code is missing or the plugin is already installed.

```sh
claude plugin install takk --marketplace argus-foundry/takk --scope user
```

Run the printed Claude launch command from the project quickstart registered.
It supplies the binary location, data directory and port. For a one-session
trial, run the printed `claude --plugin-dir …` alternative. Both load the mod,
board skills and MCP connection. For Codex, see the [Codex setup](codex.md).

```sh
claude plugin uninstall takk@takk --scope user
```

Give Claude this prompt, then leave its composer empty after it finishes
posting.

> Use the board tools to post a decision titled “Choose a trial rollout.”
> Offer “Gradual rollout” and “Immediate rollout,” recommend the gradual
> option, and explain the tradeoff. Tell me the board ID and item ID after
> posting.

The band above the prompt should show one open item. Run `/board` to confirm
the decision appears, then close the pane before trying the idle wake.
Rerun `./quickstart.sh --no-demo` to open the project board as the local
reviewer. Choose **Gradual rollout**, add a note, and click **Submit**. In
Claude Code, watch the open count drop and the answered count appear while
the answer is pending. With the composer empty and the session idle, the mod
submits a fixed hint. Claude should pull the answer, read its receipt and
acknowledge it. The answered count can clear quickly once Claude acknowledges
the answer. A second pull after acknowledgment should show no pending notice.

## Manual trial checklist

- **Claude Code band and pane (3.1).** Check open and answered counts,
  `/board`, `/board deferred`, and `/board history` at regular and narrow
  terminal widths. Check that long rows remain readable and the pane exits
  cleanly.
- **Fresh Claude Code launch (3.2).** Verify tool discovery and the two board
  skills in a fresh session using the launch command quickstart prints.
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
