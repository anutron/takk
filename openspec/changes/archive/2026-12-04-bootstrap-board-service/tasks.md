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
- [x] 2.6 Verify local single-user launch, persistent SQLite, REST, MCP and Decide from one binary. Document the operator setup and health checks in the quickstart.
- [ ] 2.7 Deferred to **Hosted single-user deployment trial**. Verify deployment, HTTPS health checks and persistence through a restart on the hosted environment.

## 3. P1 plugin, board mod and pull workflow

- [ ] 3.1 Deferred to **Aaron's manual Claude Code and Codex trial**. Review the implemented counts band, pane and controls at regular and narrow widths.
- [ ] 3.2 Deferred to **Aaron's manual Claude Code and Codex trial**. Verify a fresh launch with the packaged MCP config, skills and board commands after transfer or approval.
- [ ] 3.3 Deferred to **Aaron's manual Claude Code and Codex trial**. Exercise the implemented wake and catch-up with typed or queued input, dialogs, reload, reconnect and the Thanx managed plugin active.
- [ ] 3.4 Deferred to **Aaron's manual Claude Code and Codex trial**. Use the documented on-demand and turn-end pull, receipt and acknowledgment workflow in a manually launched Codex session.
- [x] 3.5 Verify the packaged mod offline with `claude plugin test` and `claude plugin validate`.
- [ ] 3.6 Deferred to **Human-authorized Claude pane**. Let humans answer directly in the pane and launch it with a scoped review session.

See `docs/quickstart.md` for Aaron's checklist, including the browser trial for custom-kind fallback, safe rendering, partial-conflict drafts and retry after a lost response.

## 4. P2 standalone trials and Argus integration readiness

- [ ] 4.1 Deferred to **Hosted single-user deployment trial** and **Aaron's manual Claude Code and Codex trial**. Compare credential setup, ownership modes and manual overrides across hosted browser, REST, generic MCP, Claude plugin/mod and standalone Codex.
- [ ] 4.2 Deferred to **Standalone distribution after repository transfer**. Use trial results to settle defaults and prepare service/plugin distribution from `argus-foundry/takk`, including deciding the license and completing plugin-directory metadata.

## 5. P3 Argus handoff

- [ ] 5.1 Deferred to **Argus board cutover**. Hand the trial results and versioned REST contract to the separate Argus change. Carry forward client parity, durable notice handoff, Task evidence, resident approval authority, archive/recovery, import, rollback and retirement expectations from the design.

## Later decisions

- **Codex resume and launcher evaluation.** Evaluate the opt-in resume adapter independently from a possible Codex app-server launcher.
- **Shared and multi-user hosting.** Consider after the hosted single-user trial.
