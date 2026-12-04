## Context

Argus Decide is a self-contained browser application. Takk already serves a scoped browser shell and has board lists, pinned kind definitions, revision-checked response batches and a replayable event feed.

## Goals / Non-Goals

**Goals**

- Preserve the reference layout and interaction handlers wherever the Takk data model permits.
- Keep Takk’s existing authorization, kind fallback and action receipt guarantees.

**Non-Goals**

- Argus Task cards, Task boards, finished Task history, Argus task and pane links, and the operating-system tab opener. These depend on Argus objects or launchers outside Takk’s API.
- The first-visit walkthrough and changes to Quickstart, CLI or server startup. The whole-page empty state provides the future insertion point.

## Decisions

- Port the reference HTML, styles and scripts with their original structure. Keep adaptation concentrated in the data mapping, session exchange, snapshots, actions and event loop. Serve scripts and styles as same-origin embedded assets under Takk’s content security policy.
- Normalize board and item data at the browser boundary. Use pinned kind definitions and human transitions to map options, work controls and comment semantics. Route custom kinds through the field and transition fallback.
- Keep nested rail rendering for optional `parent_board_id` and `sort_order` metadata. Publishing those fields from Argus's board roster is a cutover follow-up. Standalone Takk uses service order and flat rows. The page accepts a fragment hand-off on an open tab and has optional return-link URL and label configuration for embedding hosts.
- Use Takk board and item IDs for selection and per-item draft keys. Preserve the pinned revision, immutable action payload and action ID when retrying. Apply confirmed results individually and use event cursors to refresh snapshots.
- Keep all rendered data in DOM text nodes. Use the annotation projection required by the Go validator. Permit HTTP(S) references and support copying local paths without assuming access to the host’s home directory.
- Drive the real server through the existing Go and Node test harness and capture desktop and phone views from Chromium.

## Risks / Trade-offs

- The APIs use different response and permission models. Test each preset, the generic fallback and recovery against a real Takk server.
- Live re-rendering can move a touch target or discard edits. Keep the reference interaction guards and test arrival during editing and answer hand-off.
- The port carries substantial CSS and browser state. Keep local adaptations small and cover phone widths, including the footer outside the scrolling pane.
