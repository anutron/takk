## 1. Bootstrap and approval

- [x] 1.1 Initialize OpenSpec, document project conventions and write the five founding deltas.
- [x] 1.2 Add the Go module, central brand constant, version/help entrypoint, Makefile and repository instructions.
- [x] 1.3 Get Aaron’s approval on the founding change before starting P0 behavior.

Keep this OpenSpec change active across the build PRs. Archive it in the final implementation stage.

## 2. P0 core, REST, MCP and Decide

- [x] 2.1 Define versioned JSON and MCP contracts and conformance fixtures from the standalone scenarios.
- [x] 2.2 Test and implement persistent ownership modes, explicit boards, scoped credentials and versioned kind definitions. Exercise cross-board denial and seven enabled kinds.
- [x] 2.3 Test and implement item revisions, response batches and receipts, transactional notices, inbox acknowledgment and cursor replay. Exercise stale updates, uncertain retries, restart and retention gaps.
- [x] 2.4 Test and implement MCP board operations, kind discovery and inbox pull against the shared service.
- [x] 2.5 Test and implement the hosted Decide page with scoped tickets, kind-driven fields, annotations and recoverable submission. Exercise browser authorization, safe rendering, failures and custom kinds.
- [ ] 2.6 Verify local and hosted single-user launch, persistent SQLite, REST, MCP and Decide from one binary. Document the operator setup and health checks.

## 3. P1 plugin, board mod and pull workflow

- [ ] 3.1 Prototype the counts band, inline pane and controls using fabricated data. Review regular and narrow terminal widths in Claude Code.
- [ ] 3.2 Package MCP configuration, brand-free skills and board commands. Verify fresh installation after the repository transfer.
- [ ] 3.3 Wire safe idle wake, poll backoff, boot fencing and inbox catch-up. Exercise typed input, dialogs, reload, reconnect and the Thanx managed plugin.
- [ ] 3.4 Exercise on-demand and turn-end MCP pull in manually launched Codex and other supported hosts. Document acknowledgment and next-pull behavior.

Stage 3a progress, not yet checked off: the plugin, skills, mod, `init` credential bootstrap and Codex docs are built and tested offline, with the mod validated by `claude plugin validate` and `claude plugin test`. 3.1 still needs a review in a live Claude Code session at regular and narrow widths. 3.2 still needs a fresh installation after the repository transfer. 3.3 still needs live typed-input, dialog, reload and managed-plugin exercises. 3.4 needs a manual Codex run.

## 4. P2 standalone trials and Argus integration readiness

- [ ] 4.1 Trial hosted browser, REST, generic MCP, Claude plugin/mod and standalone Codex paths. Compare credential setup, ownership modes and manual overrides.
- [ ] 4.2 Settle standalone defaults from the trials and prepare future service/plugin distribution from `argus-foundry/takk` after transfer.

## 5. P3 Argus handoff

- [ ] 5.1 Hand the trial results and versioned REST contract to the separate Argus cutover change. Include client parity, durable notice handoff, Task evidence, resident approval authority, archive/recovery, import and rollback expectations from the design.

## Later decisions

Evaluate the opt-in Codex resume adapter independently from a possible Codex app-server launcher. Consider shared and multi-user hosting after the single-user trial.
