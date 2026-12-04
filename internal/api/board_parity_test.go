package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/argus-foundry/takk/internal/board"
)

func TestBoardParityMutations(t *testing.T) {
	f := setup(t)
	admin, agent := bearer(f.admin), bearer(f.agent)
	call := func(method, path string, status int, input any, auth map[string]string) map[string]any {
		t.Helper()
		return decode[map[string]any](t, f.call(t, method, "/api/v1"+path, status, input, auth).Body)
	}
	call("POST", "/boards/resolve", 200, map[string]any{}, agent)
	f.call(t, "PUT", "/api/v1/boards/1/members/human", 204, map[string]any{"allowed": true}, admin)
	kind := map[string]any{
		"key": "test/task", "label": "Task", "purpose": "Track work", "initial": "open",
		"states": []map[string]any{{"key": "open"}, {"key": "closed", "terminal": true}},
		"fields": []map[string]any{
			{"key": "evidence", "type": "json", "integration_only": true},
			{"key": "state", "type": "text", "integration_only": true},
		},
		"transitions": []map[string]any{
			{"key": "done", "from": "open", "to": "closed", "roles": []string{"human", "agent", "integration"},
				"feedback": "transition", "silent_roles": []string{"agent", "integration", "administrator"}},
		},
	}
	call("POST", "/kinds", 201, kind, admin)
	latest := call("POST", "/kinds", 201, kind, admin)
	f.call(t, "PATCH", "/api/v1/boards/1/settings", 200, map[string]any{"kinds": []string{"test/task", "decision"}}, admin)
	item := call("POST", "/boards/1/items", 201, map[string]any{"kind": "decision", "subject": "Work", "fields": map[string]any{
		"options": map[string]any{"options": []map[string]string{{"id": "a", "label": "A"}, {"id": "b", "label": "B"}}},
	}}, agent)
	path := fmt.Sprintf("/items/%.0f", item["id"])
	before := call("PATCH", path+"/attention", 200, map[string]any{"expected_revision": 1, "deferred": true}, admin)
	call("PATCH", path, 403, map[string]any{"expected_revision": 1, "kind": "test/task"}, agent)
	converted := call("PATCH", path, 200, map[string]any{"expected_revision": 1, "kind": "test/task"}, admin)
	if converted["kind"] != "test/task" || converted["kind_version"] != latest["version"] || converted["fields"] != nil ||
		converted["revision"] != float64(2) || converted["deferred_at"] != before["deferred_at"] || converted["created_at"] != item["created_at"] {
		t.Fatalf("conversion = %v", converted)
	}
	call("PATCH", path+"/attention", 200, map[string]any{"expected_revision": 2, "deferred": false}, admin)
	call("PATCH", path+"/attention", 200, map[string]any{"expected_revision": 2, "read": true, "as_human": "human"}, admin)
	patch := map[string]any{"expected_revision": 2, "integration_only_update": true, "expected_generation": 0,
		"fields": map[string]any{"evidence": 1}}
	observed := call("PATCH", path, 200, patch, admin)
	if observed["updated_at"] != converted["updated_at"] || observed["revision"] != float64(2) || observed["read"] != true ||
		observed["storage_generation"] != float64(1) {
		t.Fatalf("observation = %v", observed)
	}
	patch["fields"] = map[string]any{"evidence": 2}
	call("PATCH", path, 409, patch, admin)
	refreshed := call("PATCH", path, 200, map[string]any{"expected_revision": 2, "force_refresh": true}, admin)
	if refreshed["revision"] != float64(3) || refreshed["updated_at"] == observed["updated_at"] || refreshed["read"] != false {
		t.Fatalf("refresh = %v", refreshed)
	}
	close := map[string]any{"item_id": item["id"], "expected_revision": 3, "action": "done", "action_id": "close", "fields": map[string]any{"state": "done"}}
	result := call("POST", "/boards/1/responses", 200, map[string]any{"actions": []any{close}}, admin)["results"].([]any)[0].(map[string]any)
	receipt := result["receipt"].(map[string]any)
	closed := receipt["item"].(map[string]any)
	if receipt["original_updated_at"] != refreshed["updated_at"] || closed["resolved_by_role"] != "administrator" ||
		closed["terminal"] != true || closed["fields"].(map[string]any)["state"] != "done" {
		t.Fatalf("close = %v", result)
	}
	inbox := call("GET", "/inbox?board_id=1", 200, nil, agent)
	if len(inbox["notices"].([]any)) != 0 {
		t.Fatalf("unexpected notice = %v", inbox)
	}
	events := decode[board.EventPage](t, f.call(t, "GET", "/api/v1/events?board_id=1", 200, nil, admin).Body).Events
	if len(events) != 8 || events[4].Operation != "read" || events[4].PrincipalID != "human" || events[4].RelayedBy != "admin" ||
		events[5].Operation != "updated" || events[5].Revision != 2 || events[6].Operation != "updated" || events[6].Revision != 3 {
		t.Fatalf("mutation events = %+v", events)
	}
}

func TestBoardParityStartedTodoAndReadyCounts(t *testing.T) {
	f := setup(t)
	admin, agent, human := bearer(f.admin), bearer(f.agent), bearer(f.human)
	worker := must(f.service.CreateToken(t.Context(), board.Principal{ID: "worker", Role: board.Agent, Project: "project", Session: "worker",
		Grants: board.GrantRespond}, time.Time{}, 0))
	f.call(t, "POST", "/api/v1/boards/resolve", 200, map[string]any{}, agent)
	f.call(t, "PUT", "/api/v1/boards/1/members/human", 204, map[string]any{"allowed": true}, admin)
	post := func(input board.PostInput) board.Item {
		return decode[board.Item](t, f.call(t, "POST", "/api/v1/boards/1/items", 201, input, agent).Body)
	}
	run := func(action board.Response, auth map[string]string, humanID string) board.ResponseResult {
		body := map[string]any{"actions": []board.Response{action}, "as_human": humanID}
		return decode[struct{ Results []board.ResponseResult }](t,
			f.call(t, "POST", "/api/v1/boards/1/responses", 200, body, auth).Body).Results[0]
	}
	todo := post(board.PostInput{Kind: "todo", Subject: "Started work"})
	start := run(board.Response{ActionID: "start", ItemID: todo.ID, ExpectedRevision: todo.Revision, Action: "start"}, human, "")
	if start.Outcome != "started" {
		t.Fatalf("start = %+v", start)
	}
	f.call(t, "PATCH", fmt.Sprintf("/api/v1/items/%d", todo.ID), 400,
		map[string]any{"expected_revision": start.Receipt.Item.Revision, "kind": "fyi"}, admin)
	done := board.Response{ActionID: "done", ItemID: todo.ID, ExpectedRevision: start.Receipt.Item.Revision, Action: "done"}
	if result := run(done, admin, "human"); result.Outcome != "forbidden" {
		t.Fatalf("relayed close bypassed human ACL: %+v", result)
	}
	done.Action = "dropped"
	if result := run(done, bearer(worker.Secret), ""); result.Outcome != "resolved" || result.Receipt.Item.ResolvedByRole != board.Agent {
		t.Fatalf("worker drop = %+v", result)
	}
	mkAction := func(pending bool) board.Item {
		return post(board.PostInput{Kind: "action", Subject: "Run work", Fields: map[string]json.RawMessage{
			"blocking": json.RawMessage("false"), "trigger_pending": json.RawMessage(fmt.Sprint(pending)), "trigger": json.RawMessage(`"After deploy"`),
		}})
	}
	ready := mkAction(false)
	mkAction(true)
	deferred := mkAction(false)
	for _, patch := range []struct {
		item board.Item
		key  string
	}{{ready, "read"}, {deferred, "deferred"}} {
		f.call(t, "PATCH", fmt.Sprintf("/api/v1/items/%d/attention", patch.item.ID), 200,
			map[string]any{"expected_revision": patch.item.Revision, patch.key: true}, human)
	}
	counts := decode[struct{ Boards []board.BoardCount }](t,
		f.call(t, "POST", "/api/v1/boards/counts", 200, map[string]any{}, admin).Body).Boards[0]
	if got := counts.ByKind["action"]; got.Open != 2 || got.Deferred != 1 || got.Ready != 1 || got.Unread != 0 {
		t.Fatalf("action counts = %+v", got)
	}
}

func TestBoardParityHumanRelayAndDismiss(t *testing.T) {
	f := setup(t)
	admin, agent, human := bearer(f.admin), bearer(f.agent), bearer(f.human)
	f.call(t, "POST", "/api/v1/boards/resolve", 200, map[string]any{}, agent)
	f.call(t, "PUT", "/api/v1/boards/1/members/human", 204, map[string]any{"allowed": true}, admin)
	for _, input := range []map[string]string{{"kind": "decision", "subject": "Choice"}, {"kind": "fyi", "subject": "News"}} {
		f.call(t, "POST", "/api/v1/boards/1/items", 201, input, agent)
	}
	path := "/api/v1/boards/1/responses"
	actions := []map[string]any{{"item_id": 1, "expected_revision": 1, "action_id": "dismiss-1", "action": "dismiss"}}
	relay := map[string]any{"actions": actions, "as_human": "human"}
	f.call(t, "POST", path, 403, relay, human)
	first := decode[map[string]any](t, f.call(t, "POST", path, 200, relay, admin).Body)
	retry := decode[map[string]any](t, f.call(t, "POST", path, 200, map[string]any{"actions": actions}, human).Body)
	for _, got := range []map[string]any{first, retry} {
		r := got["results"].([]any)[0].(map[string]any)["receipt"].(map[string]any)
		item := r["item"].(map[string]any)
		if r["principal_id"] != "human" || r["relayed_by"] != "admin" || item["resolved_by_role"] != "human" || item["read"] != false {
			t.Fatalf("relayed receipt = %v", r)
		}
	}
	note := strings.Repeat("n", 65536)
	actions[0] = map[string]any{"item_id": 2, "expected_revision": 1, "action_id": "dismiss-2", "action": "dismiss", "note": note}
	got := decode[map[string]any](t, f.call(t, "POST", path, 200, map[string]any{"actions": actions}, admin).Body)
	r := got["results"].([]any)[0].(map[string]any)["receipt"].(map[string]any)
	if r["note"] != note || r["item"].(map[string]any)["resolved_by_role"] != "administrator" {
		t.Fatal("FYI dismissal did not preserve the note and role")
	}
	inbox := decode[map[string]any](t, f.call(t, "GET", "/api/v1/inbox?board_id=1", 200, nil, agent).Body)
	if len(inbox["notices"].([]any)) != 1 {
		t.Fatalf("notices = %v", inbox)
	}
}
