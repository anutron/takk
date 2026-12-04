## Context

Cross-board replay uses globally ordered event IDs, while retention advances separately on each board. A proxy may preserve Host or explicitly forward the public host and scheme.

## Goals / Non-Goals

**Goals:** Signal a replay gap on any accessible board, prevent reuse of erased item IDs and keep forwarding disabled by default.

**Non-goals:** Change single-board cursor format or the public item import shape.

## Decisions

Record a monotonically increasing retention version on each board whose floor advances. An all-board cursor carries the last observed version, and a newer version with a floor beyond the cursor position requires resnapshot.

Persist the item high-water mark and retain deleted identities. Import may fill unused IDs below the high-water mark and rejects retired IDs.

Allow forwarding through an explicit embed option or standalone setting. Validate that allowlist entries use the origin spelling sent by browsers.

## Risks / Trade-offs

Installations with a proxy that replaces public Host must explicitly enable forwarding. Items deleted before the upgrade leave no identities to recover.
