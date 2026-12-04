## Context

The adapter owns application-specific task policy and uses the public REST API through the Go client.

## Goals / Non-Goals

Preserve board semantics and audit history. Task state projection rules remain with the integration.

## Decisions

- Keep a storage generation in the persisted item payload. Evidence writers compare it with the authored revision inside the existing serialized write transaction. Decide continues comparing only authored revisions.
- Advance the generation whenever a write changes a protected field. Callers can guard ordinary edits and terminal transitions with the generation they observed.
- Require ordinary edit permissions for re-kind and forced refresh, and apply the new dismissal and started-todo rules only to newly versioned presets.
- Apply terminal integration patches through the pinned transition definition. Optional per-role silence lets custom kinds choose delivery policy without hard-coding an integration kind.
- Let terminal transitions check the storage generation when the caller bases its decision on observed evidence.
- Carry the relay identity outside the action fingerprint. Reauthorize against the registered human and record the authenticated relay in persisted audit data.

## Risks / Trade-offs

Existing items read with generation zero. Existing receipts lack the original timestamp, and historical imports provide it when known.
