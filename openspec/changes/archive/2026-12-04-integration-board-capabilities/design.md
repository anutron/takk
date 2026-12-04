## Context

Argus maps each board-owning role to a stable external key and opens a scoped review session through its reverse proxy. Its item identifiers must survive migration.

## Goals / Non-Goals

**Goals:** Preserve historical data and expose integration operations through REST and the Go client.

**Non-goals:** Argus-specific task validation and migration orchestration.

## Decisions

Use a nullable namespace-scoped unique key and explicit metadata patches. Validate parent ancestry in the write transaction. Aggregate counts in SQL across accessible boards and use a separate cursor scope for the cross-board event stream.

Import explicit item IDs and retain fingerprints in SQLite. Commit each batch atomically with its history and without invoking live delivery. Validate restricted fields at the shared write boundary.

Persist return links with ticket and session scope. Keep the cookie valid on the existing review paths and validate browser requests against the recorded origin. Allow explicit trusted HTTP and HTTPS origins for trusted reverse proxies.

## Risks / Trade-offs

A historical ID conflict stops the batch so callers can diagnose a mismatched migration. Cross-board cursors must account for per-board retention.
