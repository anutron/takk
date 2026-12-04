## ADDED Requirements

### Requirement: Hidden parent during review

Decide SHALL omit boards that become hidden from the rail and its nested totals when it refreshes. A visible child that remains authorized SHALL remain reachable without the hidden parent's rail entry.

#### Scenario: Hide a parent of an authorized child

- **WHEN** a parent is hidden during a review session and its child remains visible and in scope
- **THEN** the parent disappears from the rail and no rollup for the parent includes the child's counts
- **AND** the reviewer can continue loading the child's items and counts
