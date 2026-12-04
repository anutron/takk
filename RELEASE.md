# Release the Go module

Takk releases use annotated semantic version tags, starting with `v0.1.0`, on commits merged to `main`.

1. On the release commit, run `openspec validate --all --strict` and `make build test vet`. The embedded round-trip test checks schema setup, Decide assets, human review and inbox delivery.
2. Build the standalone CLI with the intended release version and verify its output. For v0.2.0, run the integration round-trip tests covering history import, cross-board delivery, and proxied human review.

   ```sh
   go build -ldflags '-X github.com/argus-foundry/takk/embed.Version=v0.2.0' -o bin/takk ./cmd/takk
   bin/takk version
   ```

   The CLI should print `takk v0.2.0`. An HTTP smoke test should return 204 from `GET /healthz` with `X-Board-Version: v0.2.0`.
3. The release owner publishes the `vX.Y.Z` tag on the verified `main` commit in the canonical Go module repository, `github.com/argus-foundry/takk`. Verify resolution with `go mod download -json github.com/argus-foundry/takk@v0.2.0`.
4. In Argus, run `make takk-bump VERSION=v0.2.0` and verify its pinned build loads Decide assets and opens or migrates its board database. Argus should use the released module without a local `replace` directive.

## Host the service

Call `embed.New` with the host's data directory and board settings. Pass the returned server as the `http.Server` handler. Stop serving requests before calling its `Close` method.

On startup, use `Bootstrap` with stable administrator and human IDs and a human display name. Persist the returned administrator token in a host-owned file with mode 0600 and supply it to bootstrap on subsequent starts. Use the administrator token with `client.New`. To issue a human review ticket for a manual board, first grant the bootstrapped human membership in that board.
