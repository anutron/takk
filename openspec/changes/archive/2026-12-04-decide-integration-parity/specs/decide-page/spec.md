## ADDED Requirements

### Requirement: Integration review navigation

Decide SHALL traverse visible boards using parent board metadata, sibling sort order, and a stable board-ID tie-breaker. It SHALL show titles and exclude hidden boards. Boards with unresolved items SHALL remain reachable, including deferred work. A visible empty ancestor SHALL appear as a nonselectable header while it has a listed descendant. The selected board SHALL remain visible until navigation or lost authorization. Rail and tab counts SHALL reflect each local category and complete queued closures. An explicitly requested authorized board may be empty. A focused item SHALL select its owner and category.

Standalone Argus task boards identified by external keys of the form `argus:task:<role_id>` SHALL appear in a flat Tasks group after the team boards, sorted by title with a board-ID tie-breaker. Board selection and drafts SHALL remain keyed by the Takk board ID if the owner changes its name or moves to the team rail.

#### Scenario: Board hierarchy through a trusted proxy

- **WHEN** a human exchanges a launch ticket on an allowed same-path proxy origin with visible nested boards, hidden boards, and a session return link
- **THEN** all requests stay on that origin, the rail follows the visible hierarchy and order, and the page exposes the session return link.

#### Scenario: Task-owned boards

- **WHEN** both team and standalone task boards are available
- **THEN** the Tasks group follows the team hierarchy and uses each task board’s current title.

### Requirement: Read-only integration tasks

Decide SHALL show the integration task kind in a Tasks tab, with task state, blocker details, release readiness, PR link and evidence summary from the item and kind fields. Tasks SHALL have no response, annotation or defer controls. The tab SHALL keep finished items behind a Show finished control and render Done and Dropped outcomes with expandable notes. Task launch focus SHALL select the owning board and Tasks tab, enabling history and expanding the item when finished.

#### Scenario: Inspect a task with a queued response

- **WHEN** the human focuses an active or finished Task with a response queued on another tab
- **THEN** task inspection and history leave the response intact and add no task response.

### Requirement: Review interaction parity

Decide SHALL support implicit FYI comments and note-only action or todo feedback. Closing responses SHALL fold to receipts and advance focus with a progress cue in the current tab. The same numbered response controls SHALL work by keyboard, pointer and touch. Review queued SHALL show only queued responses, with written recovery available for closed or unavailable cards. Submit and Submit & close SHALL share revision checks and receipt-backed retries. At 600 CSS pixels or less the footer SHALL reserve its own space and expose secondary actions and deferred work through its overflow sheet. Standard tabs SHALL remain reachable at 360 CSS pixels without horizontal scrolling.

An already-closed response with an exact matching item and action SHALL settle a closing action when no written feedback remains to deliver. A note or annotation rejected because its item closed SHALL stay recoverable. A trigger-readiness update that keeps the authored revision SHALL preserve queued work.

#### Scenario: Phone response and deferred visibility

- **WHEN** a user queues a completion on a phone, follows the next-card hand-off, then clears the queue
- **THEN** the last response remains reachable above the footer and deferred work remains discoverable via overflow.

### Requirement: Relaunch browser review in place

The native launch command SHALL try to activate an existing Decide tab at the same origin and exact page path in supported macOS default browsers. It SHALL deliver the launch fragment to that document and fall back to the system opener when browser automation is unavailable, denied or slow. The page SHALL remove the new ticket fragment before exchange and preserve the same human’s drafts when applying the requested board and item.

#### Scenario: Launch a second board

- **WHEN** the new launch concerns the same origin and human as an existing review
- **THEN** the reused document applies the new focus and keeps the earlier draft.
