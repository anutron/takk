## Why

The TUI needs to start following board events without replaying retained history and display a small window of finished items without scanning the board's full history.

## What changes

- Add a read endpoint that returns the event stream's current cursor using its existing authorization scope.
- Add an opt-in terminal order to board item lists, with kind inclusion and exclusion and bounded cursor pagination.
- Document both options in REST and the exported Go client.

## Capabilities

### New capabilities

### Modified capabilities

- `board-integration`: Add bounded reads for refresh and finished history.

## Impact

The change affects the board read service, REST routes, Go client, and SQLite indexes. Existing request defaults and representations remain compatible.
