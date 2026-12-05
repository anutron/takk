# Release the Go module

Takk releases use annotated semantic version tags, starting with `v0.1.0`, on commits merged to `main`.

1. On the release commit, run `openspec validate --all --strict` and `make build test vet`. The embedded round-trip test checks schema setup, Decide assets, human review and inbox delivery.
2. Run the Chromium suite with `TAKK_E2E_BROWSER=1 make e2e` and Playwright and Chromium available. For v0.4.0, this checks that Decide refreshes evidence without invalidating a queued response. The embedded tests cover relayed and direct receipts, atomic task closing and historical field projection after reopening the database. Build the standalone CLI with the release version and verify its output.

   ```sh
   go build -ldflags '-X github.com/argus-foundry/takk/embed.Version=v0.4.0' -o bin/takk ./cmd/takk
   bin/takk version
   ```

   The CLI should print `takk v0.4.0`. An HTTP smoke test should return 204 from `GET /healthz` with `X-Board-Version: v0.4.0`.
3. The release owner publishes the `v0.4.0` tag on the verified `main` commit in the canonical Go module repository, `github.com/argus-foundry/takk`. Verify resolution with `go mod download -json github.com/argus-foundry/takk@v0.4.0`.
4. In Argus, run `make takk-bump VERSION=v0.4.0` and verify its pinned build loads Decide assets and opens or migrates its board database. Argus should use the released module without a local `replace` directive.

## v0.8.1

- The embedded Settings page shows the owner's display name and saves it in the board's `config.toml`. While `embed.Options.SettingsPage` is set, `Server.Bootstrap` keeps a saved name instead of applying `BootstrapOptions.HumanName`, so a host restart no longer overwrites it. Until the owner saves a name, the host's name applies as before.

## v0.8.0

- Embedded hosts can mount the board's own Settings page with `embed.Options.SettingsPage`. The page stores the theme and live board defaults in the host's data directory, hides standalone-only settings and can show host-owned `host.` fields from an `embed.HostSettings` backend. See `docs/settings.md`.

## v0.7.0

- The board, Decide, Settings, and onboarding share eight built-in themes plus System. Prism preserves the existing dark glass design. Ink provides higher contrast and stronger focus indicators.
- Standalone MCP can validate and install derived TOML themes. Embedded hosts can select built-in or custom themes with `embed.Options.Theme` and `Server.SetTheme`.

## v0.6.0

- All human-role credentials, including browser sessions and bearer tokens, check board visibility on every board request. Hiding a board immediately blocks new reads and responses and removes the board from Decide on refresh. A visible child remains available if it is in scope. Unhiding restores access when the credential is still valid and retains board scope and membership. Administrators and integrations retain their existing access.

## Upcoming API additions

- Use `GET /api/v1/events/head` or Go `Client.EventsHead` to follow changes from the current event position.
- Use `order=recent_terminal` with the items endpoint or Go `Client.ListItems` to page through finished items newest first and optionally exclude a kind.

Consumers that support older servers should probe `GET /api/v1/events/head`
with their normal event authentication before requesting `order=recent_terminal`.
Pre-v0.5.0 servers return HTTP 404 for the head endpoint and silently use the
default item order if sent the new order parameter.

## Host the service

Call `embed.New` with the host's data directory and board settings. Pass the returned server as the `http.Server` handler. Stop serving requests before calling its `Close` method.

On startup, use `Bootstrap` with stable administrator and human IDs and a human display name. Persist the returned administrator token in a host-owned file with mode 0600 and supply it to bootstrap on subsequent starts. Use the administrator token with `client.New`. To issue a human review ticket for a manual board, first grant the bootstrapped human membership in that board.
