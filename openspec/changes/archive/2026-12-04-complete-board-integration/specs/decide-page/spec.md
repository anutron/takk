## MODIFIED Requirements

### Requirement: Live updates and draft preservation

The page SHALL consume authenticated invalidations through the versioned events API and refresh the relevant snapshots on external changes. Refreshes SHALL preserve selected board and tab, scroll, active card, focused editor and typed text wherever the corresponding target remains valid. Stale drafts SHALL require reconfirmation against the new authored revision. Integration field updates that keep the authored revision SHALL refresh visible evidence without requiring draft reconfirmation. Removed or revoked items SHALL retain written notes and annotations in a copyable recovery disclosure. Interrupted event requests SHALL resume without duplicating actions. Clipboard rejection SHALL offer selectable copy text.

#### Scenario: An item arrives while the human writes a note

- **WHEN** the agent posts another item while an editor is focused
- **THEN** the new item and counts appear and the typed text, editor focus and selection are preserved

#### Scenario: Evidence updates while a response is queued

- **WHEN** an integration updates evidence at the current authored revision of an item with a queued response
- **THEN** the fresh evidence appears and the queued response remains selected
