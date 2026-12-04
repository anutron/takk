"use strict";

(() => {
  const $ = id => document.getElementById(id);
  const labels = {
    decision: "Decisions", fyi: "FYIs", action: "Actions", todo: "Todos",
    answer: "Answer", comment: "Comment", dismiss: "Dismiss",
    comment_and_dismiss: "Comment and dismiss", done: "Done", dropped: "Drop", start: "Start",
  };
  const presets = ["decision", "fyi", "action", "todo"];
  const accepted = new Set(["answered", "commented", "transitioned", "dismissed", "resolved", "started"]);
  const views = { open: "Open", deferred: "Deferred", closed: "History" };
  let session, boardID, kindKey, view = "open", pendingLaunch, initialFocus;
  let boards = new Map(), drafts = {}, outcomes = new Map();
  let generation = 0, reading, busy = false, finished = false, launching = false;
  let selection, selectionTimer, pollTimer;
  let principal = stored(sessionStorageValue, "review.principal", "");

  function sessionStorageValue() { return window.sessionStorage; }
  function localStorageValue() { return window.localStorage; }

  function stored(storage, key, fallback) {
    try { return JSON.parse(storage().getItem(key)) ?? fallback; }
    catch { return fallback; }
  }

  function write(storage, key, value) {
    try { storage().setItem(key, JSON.stringify(value)); return true; }
    catch { return false; }
  }

  function loadDrafts(id) {
    principal = id;
    if (id) write(sessionStorageValue, "review.principal", id);
    drafts = id ? stored(localStorageValue, "review.drafts." + id, {}) : {};
  }

  function persist() {
    if (principal && !write(localStorageValue, "review.drafts." + principal, drafts)) {
      notice("Drafts can be kept in this tab. Browser storage is unavailable.");
    }
  }

  function el(tag, className = "", text = "") {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text) node.textContent = text;
    return node;
  }

  function button(text, click, className = "") {
    const node = el("button", className, text);
    node.type = "button";
    node.addEventListener("click", click);
    return node;
  }

  function pressed(node, value) {
    node.setAttribute("aria-pressed", String(value));
    return node;
  }

  function notice(text) { $("status").textContent = text; }
  function title(key) { return labels[key] || key.replace(/[_-]/g, " "); }
  function itemView(item) { return item.terminal ? "closed" : item.deferred_at ? "deferred" : "open"; }
  function currentItem(id) {
    for (const entry of boards.values()) {
      const item = entry.items.get(id);
      if (item) return item;
    }
    return undefined;
  }
  function definition(entry, item) { return entry.definitions.get(item.kind + "/" + item.kind_version); }
  function newID() {
    return Array.from(crypto.getRandomValues(new Uint8Array(16)), n => n.toString(16).padStart(2, "0")).join("");
  }

  class RequestError extends Error {
    constructor(status, message) { super(message); this.status = status; }
  }

  async function api(path, { method = "GET", data, signal, credential = session } = {}) {
    const headers = { Accept: "application/json" };
    if (data !== undefined) headers["Content-Type"] = "application/json";
    if (credential?.csrf) headers["X-CSRF-Token"] = credential.csrf;
    const response = await fetch("/api/v1" + path, {
      method, headers, signal, body: data === undefined ? undefined : JSON.stringify(data),
      cache: "no-store", credentials: "same-origin", redirect: "error",
    });
    const body = await response.json().catch(() => null);
    if (!response.ok || !body) throw new RequestError(response.status, body?.message || "Could not complete the request.");
    return body;
  }

  function captureLaunch() {
    const hash = new URLSearchParams(location.hash.slice(1));
    if (!hash.has("ticket")) return;
    const query = new URLSearchParams(location.search);
    const board = Number(hash.get("board") || query.get("board")) || undefined;
    const focus = Number(hash.get("item") || query.get("item")) || undefined;
    if (board) query.set("board", String(board));
    if (focus) query.set("item", String(focus));
    const search = query.toString();
    history.replaceState(null, "", location.pathname + (search ? "?" + search : ""));
    return { ticket: hash.get("ticket"), board, focus };
  }

  function invalidateReads() {
    generation++;
    reading?.abort();
    reading = undefined;
  }

  function dismissSelection() {
    selection = undefined;
    $("annotate-selection").hidden = true;
  }

  function expire(text) {
    invalidateReads();
    session = undefined;
    boards.clear();
    $("refresh").hidden = true;
    $("live-status").textContent = "";
    notice(text + " Open a fresh review link. Your drafts are available to copy.");
    render();
  }

  async function launch(launchRequest) {
    if (launching || busy || finished) return;
    launching = true;
    invalidateReads();
    if (launchRequest) {
      session = undefined;
      boardID = launchRequest.board || boardID;
      initialFocus = launchRequest.focus;
      notice("Opening review session…");
    }
    try {
      const next = launchRequest
        ? await api("/human-sessions", { method: "POST", data: { ticket: launchRequest.ticket }, credential: null, signal: AbortSignal.timeout(8000) })
        : await api("/human-sessions/current", { signal: AbortSignal.timeout(8000) });
      if (principal !== next.principal_id) {
        boards.clear();
        outcomes.clear();
        loadDrafts(next.principal_id);
      }
      session = next;
      $("refresh").hidden = false;
      notice("");
      await refresh(true);
    } catch {
      expire(launchRequest ? "The review link could not be opened." : "There is no active review session.");
    } finally {
      launching = false;
      runPendingLaunch();
    }
  }

  function runPendingLaunch() {
    if (busy || launching || !pendingLaunch || finished) return;
    const next = pendingLaunch;
    pendingLaunch = undefined;
    void launch(next);
  }

  async function readBoard(board, prior, signal) {
    if (prior) {
      const page = await api("/events?board_id=" + board.id + "&limit=1&cursor=" + encodeURIComponent(prior.cursor), { signal });
      if (!page.resnapshot && !page.events.length) return { ...prior, board };
    }
    for (let attempt = 0; attempt < 3; attempt++) {
      let after = 0, cursor, counts, changed = false;
      const items = new Map(), definitions = new Map();
      do {
        const snapshot = await api("/boards/" + board.id + "/items?include_closed=true&include_deferred=true&include_definitions=true&limit=100&after_id=" + after, { signal });
        if (cursor && cursor !== snapshot.cursor) { changed = true; break; }
        cursor = snapshot.cursor;
        counts = snapshot.counts;
        for (const item of snapshot.items) items.set(item.id, item);
        for (const kind of snapshot.definitions || []) definitions.set(kind.key + "/" + kind.version, kind);
        after = snapshot.next_id;
      } while (after);
      if (!changed) return { board, items, definitions, counts, cursor };
    }
    throw new Error("Board changed while loading");
  }

  async function refresh(force = false) {
    if (!session || reading || busy || finished) return;
    const version = generation;
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]);
    reading = controller;
    try {
      const roster = await api("/boards?limit=100", { signal });
      const results = await Promise.all(roster.boards.map(async board => {
        try { return await readBoard(board, force ? undefined : boards.get(board.id), signal); }
        catch (err) {
          if (err.status === 403) return null;
          throw err;
        }
      }));
      if (version !== generation || finished) return;
      const next = new Map(results.filter(Boolean).map(entry => [entry.board.id, entry]));
      const changed = next.size !== boards.size || [...next].some(([id, entry]) =>
        boards.get(id)?.cursor !== entry.cursor || boards.get(id)?.board.name !== entry.board.name);
      const editing = document.activeElement?.matches("textarea, input, select") ||
        document.querySelector("dialog[open]") || !getSelection()?.isCollapsed;
      const removed = [...boards.keys()].some(id => !next.has(id));
      if (!force && changed && editing && !removed) {
        $("live-status").textContent = "Board updates are ready. Refresh to review them.";
        return;
      }
      if (changed || force) {
        boards = next;
        if (!boards.has(boardID)) {
          boardID = [...boards.values()].find(entry => entry.counts.open)?.board.id ||
            [...boards.values()].find(entry => entry.counts.deferred)?.board.id || boards.keys().next().value;
          kindKey = undefined;
        }
        if (initialFocus) {
          const item = currentItem(initialFocus);
          if (item) {
            boardID = item.board_id;
            kindKey = item.kind;
            view = itemView(item);
          }
        }
        render();
        if (initialFocus) {
          const card = $("item-" + initialFocus);
          card?.focus();
          card?.scrollIntoView({ block: "nearest" });
          initialFocus = undefined;
        }
      }
      $("live-status").textContent = "";
    } catch (err) {
      if (version !== generation || finished) return;
      if (err.status === 401) expire("The review session expired.");
      else $("live-status").textContent = "Live updates paused. Refresh to try again.";
    } finally {
      if (reading === controller) reading = undefined;
      schedulePoll();
    }
  }

  function schedulePoll() {
    clearTimeout(pollTimer);
    if (session && !busy && !finished && !document.hidden) {
      pollTimer = setTimeout(refresh, 4500);
    }
  }

  function itemDraft(item) { return drafts[item.id]; }

  function saveDraft(item, draft) {
    if (!draft.action && !draft.note && !draft.annotations?.length && !draft.frozen) {
      delete drafts[item.id];
    } else {
      drafts[item.id] = {
        board: item.board_id, subject: item.subject, revision: item.revision,
        boardName: boards.get(item.board_id)?.board.name, ...draft,
      };
    }
    persist();
    updateFooter();
  }

  function stale(item, draft) { return draft.revision !== item.revision; }

  function transitions(kind, item) {
    return (kind?.transitions || []).filter(t => t.from === item.state && t.roles.includes("human"));
  }

  function optionsFor(item, transition) { return item.fields?.[transition.options_field]; }

  function noteProblem(item, draft, transition) {
    if (new TextEncoder().encode(draft.note || "").length > 4096) return "Keep the note within 4 KiB.";
    if (!transition) return "Choose an action.";
    if (transition.feedback === "silent" && (draft.note?.trim() || draft.annotations?.length)) {
      return "Clear written feedback or choose an action that sends it.";
    }
    const options = optionsFor(item, transition);
    const required = transition.require_feedback || transition.feedback === "comment";
    if (required && !draft.note?.trim() && !draft.annotations?.length) return "Add a note or annotation.";
    if (transition.feedback === "transition" && !transition.allow_annotations && draft.annotations?.length) {
      return "Remove the annotations or choose an action that sends them.";
    }
    if (transition.feedback === "answer" && (!options || draft.choice === "other" ||
        options.require_alternate_note && draft.choice !== options.recommended) && !draft.note?.trim()) {
      return "Add a note for this answer.";
    }
    return "";
  }

  function queued() {
    return Object.entries(drafts).flatMap(([id, draft]) => {
      const entry = boards.get(draft.board);
      const item = entry?.items.get(Number(id));
      if (!entry) return [];
      if (draft.frozen) return [{ id, entry, item, draft, problem: "" }];
      if (!item || item.terminal || !draft.action) return [];
      const transition = transitions(definition(entry, item), item).find(t => t.key === draft.action);
      const problem = stale(item, draft) ? "Review the changed item." : noteProblem(item, draft, transition);
      return [{ id, entry, item, draft, problem }];
    });
  }

  function updateFooter() {
    const rows = queued();
    const sent = rows.some(row => row.draft.frozen);
    $("controls").hidden = finished || (!session && !Object.keys(drafts).length);
    $("review").disabled = busy || !rows.length;
    $("review").textContent = rows.length ? "Review queued (" + rows.length + ")" : "Review queued";
    $("copy").disabled = busy || !Object.keys(drafts).length;
    $("submit").disabled = $("submit-close").disabled = busy || !session?.can_respond ||
      !rows.length || rows.some(row => row.problem);
    $("submit").textContent = sent ? "Retry submission" : "Submit";
    $("submit-close").textContent = sent ? "Retry & close" : "Submit & close";
  }

  function groupedKinds(entry) {
    const keys = new Set(presets);
    for (const item of entry.items.values()) keys.add(item.kind);
    return [...keys];
  }

  function kindLabel(entry, key) {
    return labels[key] || [...entry.definitions.values()].find(def => def.key === key)?.label || title(key);
  }

  function render() {
    const focusID = document.activeElement?.id;
    dismissSelection();
    const nav = $("boards"), tabs = $("tabs"), viewBar = $("views"), cards = $("cards");
    nav.replaceChildren();
    tabs.replaceChildren();
    viewBar.replaceChildren();
    cards.replaceChildren();
    for (const entry of boards.values()) {
      const { board, counts } = entry;
      const row = pressed(button(board.name, () => {
        boardID = board.id;
        $("main").scrollTop = 0;
        notice("");
        render();
        $("board-" + boardID)?.focus();
      }, "board-row"), board.id === boardID);
      row.id = "board-" + board.id;
      const tallies = el("span", "tallies");
      for (const key of presets) {
        const count = counts.by_kind[key];
        const value = (count?.open || 0) + (count?.deferred || 0);
        const tally = el("span", "tally " + key + (value ? "" : " zero"), String(value));
        tally.title = kindLabel(entry, key);
        tally.setAttribute("aria-label", kindLabel(entry, key) + " " + value);
        tallies.append(tally);
      }
      row.append(tallies);
      nav.append(row);
    }
    const entry = boards.get(boardID);
    if (entry) {
      const kinds = groupedKinds(entry);
      if (!kindKey || !kinds.includes(kindKey)) {
        kindKey = kinds.find(key => entry.counts.by_kind[key]?.open) ||
          kinds.find(key => entry.counts.by_kind[key]?.deferred) || "decision";
        if (!entry.counts.by_kind[kindKey]?.open && entry.counts.by_kind[kindKey]?.deferred) view = "deferred";
      }
      for (const key of kinds) {
        const label = kindLabel(entry, key) + " " + (entry.counts.by_kind[key]?.[view] || 0);
        const tab = pressed(button(label, () => { kindKey = key; notice(""); render(); $("kind-" + key)?.focus(); }), key === kindKey);
        tab.id = "kind-" + key;
        tabs.append(tab);
      }
      for (const [key, label] of Object.entries(views)) {
        const count = entry.counts.by_kind[kindKey]?.[key] || 0;
        const control = pressed(button(label + " " + count, () => { view = key; notice(""); render(); $("view-" + key)?.focus(); }), key === view);
        control.id = "view-" + key;
        viewBar.append(control);
      }
      const matching = [...entry.items.values()].filter(item => item.kind === kindKey && itemView(item) === view);
      const band = item => item.kind === "todo" || item.fields?.trigger_pending ? 2 : item.fields?.blocking ? 0 : 1;
      matching.sort((a, b) => band(a) - band(b) || a.id - b.id);
      const recommended = matching.filter(item => item.kind === "decision" && item.fields?.options?.recommended &&
        !item.terminal && !itemDraft(item));
      if (session.can_respond && recommended.length) {
        viewBar.append(button("Take recommendations", () => {
          for (const item of recommended) saveDraft(item, { action: "answer", choice: item.fields.options.recommended });
          render();
        }, "recommend-all"));
      }
      for (const item of matching) cards.append(renderCard(entry, item));
      if (!matching.length) cards.append(el("p", "empty", view === "open" ? "Nothing open for " + entry.board.name + "." :
        view === "closed" ? "No finished items." : "No deferred items."));
    } else if (session) {
      cards.append(el("p", "empty", "No boards available for review."));
    }
    renderRecovery();
    updateFooter();
    if (focusID) $(focusID)?.focus({ preventScroll: true });
  }

  function textField(parent, path) {
    parent.dataset.field = path;
    return parent;
  }

  function showOptions(container, item, field, options, draft, answer, locked) {
    const recommended = options.recommended;
    for (const option of options.options || []) {
      const selected = draft?.action === answer?.key && draft?.choice === option.id;
      const box = el("div", "option" + (selected ? " selected" : ""));
      const heading = textField(BoardMarkup.inline(el("h3"), option.label), field.key + "." + option.id + ".label");
      box.append(heading);
      if (option.id === recommended) box.append(el("span", "badge", "Recommended"));
      for (const key of ["summary", "upside", "downside"]) {
        if (!option[key]) continue;
        if (key !== "summary") box.append(el("span", "field-label", key === "upside" ? "Upside" : "Downside"));
        box.append(textField(BoardMarkup.inline(el("p"), option[key]), field.key + "." + option.id + "." + key));
      }
      if (option.id === recommended && options.reason) {
        box.append(textField(BoardMarkup.inline(el("p", "reason"), options.reason), item.kind === "decision" ? "reason" : field.key + ".reason"));
      }
      if (answer) {
        const choose = pressed(button(selected ? "Selected" : "Choose " + option.label,
          () => selectAction(item, answer.key, option.id)), selected);
        choose.disabled = locked;
        box.append(choose);
      }
      container.append(box);
    }
    if (answer) {
      const other = pressed(button("Something else", () => selectAction(item, answer.key, "other"), "other"),
        draft?.action === answer.key && draft?.choice === "other");
      other.disabled = locked;
      container.append(other);
    }
  }

  function selectAction(item, action, choice = "") {
    const draft = itemDraft(item) || {};
    if (draft.frozen || (draft.revision && stale(item, draft))) return;
    if (action === "dismiss" && draft.annotations?.length) action = "comment_and_dismiss";
    outcomes.delete(item.id);
    saveDraft(item, { ...draft, action, choice, implicit: false });
    render();
    const card = $("item-" + item.id);
    if (choice === "other") card?.querySelector("textarea")?.focus();
    else card?.focus({ preventScroll: true });
  }

  function renderCard(entry, item) {
    const draft = itemDraft(item);
    const kind = definition(entry, item);
    const available = session.can_respond && !item.terminal ? transitions(kind, item) : [];
    const changed = draft && stale(item, draft);
    const locked = busy || !!draft?.frozen || changed || !session.can_respond;
    const card = el("article", "card" + (item.terminal ? " terminal" : ""));
    card.id = "item-" + item.id;
    card.tabIndex = -1;
    card.dataset.itemId = item.id;
    card.setAttribute("aria-labelledby", "subject-" + item.id);
    const heading = BoardMarkup.inline(el("h2"), item.subject);
    heading.id = "subject-" + item.id;
    const meta = el("div", "meta");
    meta.append(el("span", "", (kind?.label || title(item.kind)) + " #" + item.id));
    if (item.fields?.blocking) meta.append(el("span", "badge", "Blocking"));
    if (item.fields?.trigger_pending) meta.append(el("span", "badge", "Waiting for trigger"));
    if (item.started_at) meta.append(el("span", "badge", "Started"));
    if (item.kind === "fyi" && !item.read && !item.terminal) meta.append(el("span", "badge", "Unread"));
    if (item.deferred_at && !item.terminal) meta.append(el("span", "badge", "Deferred"));
    const status = outcomes.get(item.id);
    if (status) meta.append(el("span", "result", status));
    card.append(meta, heading, textField(BoardMarkup.body(item.body), "body"));
    const fields = el("div", "fields");
    for (const field of kind?.fields || []) {
      const value = item.fields?.[field.key];
      if (value === undefined || value === null) continue;
      if (field.type === "options") {
        const answer = available.find(t => t.options_field === field.key && t.feedback === "answer");
        showOptions(fields, item, field, value, draft, answer, locked);
        continue;
      }
      const label = field.label || title(field.key);
      const part = el("div", "field");
      part.append(el("span", "field-label", label));
      if (field.key === "command") {
        const command = el("pre", "", value);
        command.dataset.annotationBoundary = "";
        part.append(command, button("Copy command", () => copyText(value)));
      } else if (field.type === "text") {
        part.append(textField(BoardMarkup.inline(el("p"), value), "fields." + field.key));
      } else {
        part.append(el("p", "", typeof value === "boolean" ? (value ? "Yes" : "No") : String(value)));
      }
      fields.append(part);
    }
    if (fields.childElementCount) card.append(fields);
    if (item.terminal) {
      if (item.outcome) card.append(el("p", "result", title(item.outcome)));
      if (item.choice) {
        const options = (kind?.fields || []).flatMap(field => item.fields?.[field.key]?.options || []);
        card.append(BoardMarkup.inline(el("p"), options.find(o => o.id === item.choice)?.label || (item.choice === "other" ? "Something else" : item.choice)));
      }
      if (item.note) card.append(BoardMarkup.inline(el("p", "submitted-note"), item.note));
      return card;
    }
    if (draft?.frozen) card.append(el("p", "hint", "Submission unconfirmed. Retry to recover its result."));
    else if (changed) {
      const message = el("div", "hint");
      message.append(el("p", "", "Changed since you answered. Review the item and reconfirm your response."));
      message.append(button("Keep note and choose again", () => {
        if (draft.annotations?.length) void copyText(draftText(draft));
        const { note } = draft;
        outcomes.delete(item.id);
        saveDraft(item, { note });
        render();
        $("item-" + item.id)?.querySelector("textarea")?.focus();
      }));
      card.append(message);
    }
    if (available.length || draft) {
      const controls = el("div", "item-actions");
      for (const transition of available) {
        if (transition.feedback === "answer" && optionsFor(item, transition)) continue;
        const control = pressed(button(title(transition.key), () => selectAction(item, transition.key)), draft?.action === transition.key);
        control.disabled = locked;
        controls.append(control);
      }
      if (controls.childElementCount) card.append(controls);
      const label = el("label", "note-label", "Note");
      label.htmlFor = "note-" + item.id;
      const note = el("textarea");
      note.id = label.htmlFor;
      note.rows = 3;
      note.maxLength = 4096;
      note.value = draft?.note || "";
      note.readOnly = locked;
      const helper = el("p", "hint");
      function updateHint() {
        const latest = itemDraft(item);
        const transition = available.find(t => t.key === latest?.action);
        helper.textContent = latest?.action ? noteProblem(item, latest, transition) : "";
      }
      note.addEventListener("input", () => {
        const next = { ...itemDraft(item), note: note.value };
        const implicit = available.find(t => t.feedback === "answer" && !optionsFor(item, t)) ||
          available.find(t => t.feedback === "comment");
        if (implicit && (!next.action || next.implicit)) {
          next.implicit = true;
          next.action = next.note.trim() || next.annotations?.length ? implicit.key : "";
          next.choice = "";
        }
        if (next.action === "dismiss" && next.note.trim() && available.some(t => t.key === "comment_and_dismiss")) {
          next.action = "comment_and_dismiss";
        }
        outcomes.delete(item.id);
        notice("");
        saveDraft(item, next);
        updateHint();
        for (const control of controls.querySelectorAll("button")) {
          pressed(control, control.textContent === title(next.action || ""));
        }
      });
      updateHint();
      card.append(label, note, helper);
      if (draft?.annotations?.length) {
        const annotations = el("ul", "annotations");
        for (const saved of draft.annotations) {
          const li = el("li");
          li.append(el("blockquote", "", saved.quote), el("p", "", saved.comment || "Suggested deletion"));
          const remove = button("Remove annotation", () => {
            const next = { ...draft, annotations: draft.annotations.filter(a => a !== saved) };
            if (!next.annotations.length && !next.note?.trim() && next.implicit) next.action = "";
            saveDraft(item, next);
            render();
          });
          remove.disabled = locked;
          li.append(remove);
          annotations.append(li);
        }
        card.append(annotations);
      }
    }
    if (session.can_respond) {
      const controls = el("div", "item-tools");
      const defer = button(item.deferred_at ? "Restore" : "Defer", () => setAttention(item, { deferred: !item.deferred_at }));
      defer.disabled = busy || !!draft?.frozen;
      controls.append(defer);
      if (item.kind === "fyi" && !item.read) {
        const read = button("Mark read", () => setAttention(item, { read: true }));
        read.disabled = busy || !!draft?.frozen;
        controls.append(read);
      }
      const canAnnotate = available.some(t => t.feedback === "comment" || t.feedback === "answer" || t.allow_annotations);
      if (canAnnotate && !locked && item.body) {
        const annotate = button("Annotate body", () => {
          const range = document.createRange();
          range.selectNodeContents(card.querySelector('[data-field="body"]'));
          setSelection(range);
          openAnnotation();
        });
        controls.append(annotate);
      }
      if (draft && !draft.frozen) controls.append(button("Clear draft", () => {
        delete drafts[item.id];
        outcomes.delete(item.id);
        persist();
        render();
      }));
      card.append(controls);
    }
    return card;
  }

  function draftText(draft) {
    return [draft.boardName, draft.subject, draft.choice || title(draft.action || ""), draft.note,
      ...(draft.annotations || []).map(a => a.quote + "\n" + (a.comment || "Suggested deletion"))].filter(Boolean).join("\n");
  }

  function renderRecovery() {
    const target = $("recovery");
    target.replaceChildren();
    const rows = Object.entries(drafts).filter(([id, draft]) => {
      const item = currentItem(Number(id));
      return !item || (item.terminal && !draft.frozen);
    });
    if (!rows.length) return;
    const details = el("details");
    details.append(el("summary", "", "Unavailable drafts (" + rows.length + ")"));
    for (const [id, draft] of rows) {
      const row = el("div", "recovery-row");
      row.append(el("p", "", (draft.boardName || "Board " + draft.board) + " · " + draft.subject),
        button("Copy draft", () => copyText(draftText(draft))));
      if (draft.frozen) {
        row.append(el("p", "hint", "Submission unconfirmed. Retry when the board is available."));
      } else {
        row.append(button("Discard draft", () => {
          delete drafts[id];
          persist();
          render();
        }));
      }
      details.append(row);
    }
    target.append(details);
  }

  async function copyText(text) {
    try {
      await navigator.clipboard.writeText(text);
      if (!finished) notice("Copied.");
    } catch {
      if (finished) return;
      $("copy-text").value = text;
      $("copy-fallback").showModal();
      $("copy-text").select();
    }
  }

  function showQueue() {
    const target = $("queue-list");
    target.replaceChildren();
    const groups = new Map();
    for (const row of queued()) {
      const id = row.entry.board.id;
      if (!groups.has(id)) groups.set(id, []);
      groups.get(id).push(row);
    }
    for (const rows of groups.values()) {
      target.append(el("h3", "", rows[0].entry.board.name));
      for (const row of rows) {
        const line = el("div", "queue-row");
        line.append(el("strong", "", row.draft.subject),
          el("p", "hint", row.problem || (row.draft.frozen ? "Unconfirmed" : title(row.draft.action))));
        if (row.item) line.append(button("Review item", () => {
          boardID = row.item.board_id;
          kindKey = row.item.kind;
          view = itemView(row.item);
          $("queue").close();
          render();
          $("item-" + row.id)?.focus();
        }));
        target.append(line);
      }
    }
    $("queue").showModal();
  }

  async function setAttention(item, change) {
    if (busy) return;
    busy = true;
    invalidateReads();
    render();
    try {
      const updated = await api("/items/" + item.id + "/attention", {
        method: "PATCH", data: { expected_revision: item.revision, ...change }, signal: AbortSignal.timeout(8000),
      });
      const draft = itemDraft(item);
      if (draft && !stale(item, draft)) saveDraft(updated, { ...draft, revision: updated.revision });
      notice(change.deferred === undefined ? "Marked read." : change.deferred ? "Item deferred." : "Item restored.");
    } catch (err) {
      notice(err.status === 409 ? "The item changed before the update. Review the latest version." : "The item update could not be confirmed.");
    } finally {
      busy = false;
      render();
      if (pendingLaunch) runPendingLaunch();
      else await refresh(true);
    }
  }

  function payload(row) {
    const { draft } = row;
    return {
      item_id: Number(row.id), expected_revision: draft.revision, action_id: newID(),
      action: draft.action, choice: draft.choice || "", note: draft.note || "",
      annotations: (draft.annotations || []).map(({ quote, ...anchor }) => anchor),
    };
  }

  function resultFor(response, action) {
    const matches = (response.results || []).filter(result =>
      result.item_id === action.item_id && result.action_id === action.action_id);
    return matches.length === 1 ? matches[0] : undefined;
  }

  async function submit(close) {
    const rows = queued();
    if (busy || !session?.can_respond || !rows.length || rows.some(row => row.problem)) return;
    busy = true;
    invalidateReads();
    const groups = new Map();
    for (const row of rows) {
      if (!row.draft.frozen) row.draft.frozen = payload(row);
      const id = row.entry.board.id;
      if (!groups.has(id)) groups.set(id, []);
      groups.get(id).push(row.draft.frozen);
    }
    persist();
    render();
    let sent = 0, failed = 0;
    try {
      for (const [id, actions] of groups) {
        for (let start = 0; start < actions.length; start += 16) {
          const batch = actions.slice(start, start + 16);
          let response;
          try {
            response = await api("/boards/" + id + "/responses", {
              method: "POST", data: { actions: batch }, signal: AbortSignal.timeout(12000),
            });
          } catch {
            failed += batch.length;
            continue;
          }
          for (const action of batch) {
            const result = resultFor(response, action);
            if (accepted.has(result?.outcome) && result.receipt?.action_id === action.action_id) {
              delete drafts[action.item_id];
              outcomes.set(action.item_id, result.outcome === "commented" ? "Comment sent" : "Sent");
              sent++;
            } else {
              failed++;
              if (["conflict", "closed", "forbidden", "invalid", "not_found"].includes(result?.outcome)) {
                delete drafts[action.item_id].frozen;
                outcomes.set(action.item_id, result.outcome === "conflict" ? "Item changed" :
                  result.outcome === "closed" ? "Item closed before this response" : result.error || "Response needs attention");
              }
            }
          }
          persist();
        }
      }
    } finally {
      busy = false;
      const unavailableDrafts = Object.values(drafts).some(draft => draft.frozen);
      if (close && !failed && !unavailableDrafts && !pendingLaunch) {
        finished = true;
        notice("Responses sent. You can close this tab.");
        boards.clear();
        render();
        window.close();
      } else {
        notice(failed ? sent + " sent · " + failed + " need attention." :
          unavailableDrafts ? "Responses sent. Some earlier submissions remain unconfirmed." : "Responses sent.");
        render();
        if (pendingLaunch) runPendingLaunch();
        else await refresh(true);
      }
    }
  }

  function setSelection(range) {
    dismissSelection();
    if (busy || !session?.can_respond || range.collapsed) return;
    const parent = node => node.nodeType === Node.TEXT_NODE ? node.parentElement : node;
    const start = parent(range.startContainer)?.closest("[data-field]");
    const end = parent(range.endContainer)?.closest("[data-field]");
    const card = start?.closest("[data-item-id]");
    if (!card || end?.closest("[data-item-id]") !== card) return;
    const item = currentItem(Number(card.dataset.itemId));
    const draft = item && itemDraft(item);
    if (!item || item.terminal || draft?.frozen || (draft && stale(item, draft))) return;
    const available = transitions(definition(boards.get(item.board_id), item), item);
    if (!available.some(t => t.feedback === "comment" || t.feedback === "answer" || t.allow_annotations)) return;
    const fields = [...card.querySelectorAll("[data-field], [data-annotation-boundary]")];
    const a = fields.indexOf(start), b = fields.indexOf(end);
    if (a < 0 || b < a) return;
    if (fields.slice(a, b + 1).some(field => !field.dataset.field)) return;
    const offset = (field, node, pos) => {
      const before = document.createRange();
      before.selectNodeContents(field);
      before.setEnd(node, pos);
      return before.toString().length;
    };
    const lo = offset(start, range.startContainer, range.startOffset);
    const hi = offset(end, range.endContainer, range.endOffset);
    const quote = fields.slice(a, b + 1).map((field, index) =>
      field.textContent.slice(index === 0 ? lo : 0, index === b - a ? hi : undefined)).join("\n");
    if (!quote.trim()) return;
    selection = {
      item, quote, start_path: start.dataset.field, end_path: end.dataset.field,
      start_offset: lo, end_offset: hi,
      prefix: Array.from(start.textContent.slice(0, lo)).slice(-64).join(""),
      suffix: Array.from(end.textContent.slice(hi)).slice(0, 64).join(""),
    };
    $("annotate-selection").hidden = false;
  }

  function openAnnotation() {
    if (!selection) return;
    $("selection-quote").textContent = selection.quote;
    $("annotation-note").value = "";
    $("annotation-error").textContent = "";
    $("annotate-selection").hidden = true;
    $("annotation").showModal();
    $("annotation-note").focus();
  }

  async function saveAnnotation(type) {
    const selected = selection;
    if (!selected) return;
    const { item, quote, ...anchor } = selected;
    const draft = { ...itemDraft(item) };
    const comment = $("annotation-note").value;
    const encoder = new TextEncoder();
    if ((type === "COMMENT" && !comment.trim()) || encoder.encode(comment).length > 4096 || draft.annotations?.length >= 20) {
      $("annotation-error").textContent = "Enter a comment within 4 KiB. Each item can carry up to 20 annotations.";
      return;
    }
    try {
      const digest = await crypto.subtle.digest("SHA-256", encoder.encode(quote));
      if (selection !== selected) return;
      const hash = Array.from(new Uint8Array(digest), n => n.toString(16).padStart(2, "0")).join("");
      const available = transitions(definition(boards.get(item.board_id), item), item);
      draft.annotations = [...(draft.annotations || []), {
        ...anchor, annotation_id: newID(), type, comment, quote, selected_text_hash: hash,
      }];
      if (draft.action === "dismiss" && available.some(t => t.key === "comment_and_dismiss")) {
        draft.action = "comment_and_dismiss";
      } else if (!draft.action) {
        draft.action = available.find(t => t.feedback === "comment")?.key ||
          available.find(t => t.allow_annotations)?.key || "";
        draft.implicit = true;
      }
      saveDraft(item, draft);
      $("annotation").close();
      getSelection()?.removeAllRanges();
      render();
    } catch {
      $("annotation-error").textContent = "Could not save this annotation.";
    }
  }

  $("annotate-selection").addEventListener("pointerdown", event => { event.preventDefault(); });
  $("annotate-selection").addEventListener("click", openAnnotation);
  document.addEventListener("selectionchange", () => {
    clearTimeout(selectionTimer);
    selectionTimer = setTimeout(() => {
      if ($("annotation").open) return;
      const text = getSelection();
      if (text?.rangeCount) setSelection(text.getRangeAt(0));
      else dismissSelection();
    }, 200);
  });

  $("refresh").addEventListener("click", () => {
    invalidateReads();
    void refresh(true);
  });
  $("review").addEventListener("click", showQueue);
  $("copy").addEventListener("click", () => copyText(Object.values(drafts).map(draftText).join("\n\n")));
  $("submit").addEventListener("click", () => submit(false));
  $("submit-close").addEventListener("click", () => submit(true));
  $("queue-close").addEventListener("click", () => $("queue").close());
  $("copy-close").addEventListener("click", () => $("copy-fallback").close());
  $("annotation-close").addEventListener("click", () => $("annotation").close());
  $("save-comment").addEventListener("click", () => saveAnnotation("COMMENT"));
  $("save-deletion").addEventListener("click", () => saveAnnotation("DELETION"));
  document.addEventListener("visibilitychange", () => {
    clearTimeout(pollTimer);
    if (!document.hidden) void refresh();
  });
  window.addEventListener("hashchange", () => {
    const requested = captureLaunch();
    if (!requested) return;
    finished = false;
    pendingLaunch = requested;
    runPendingLaunch();
  });

  const requested = captureLaunch();
  const query = new URLSearchParams(location.search);
  boardID = requested?.board || Number(query.get("board")) || undefined;
  initialFocus = requested?.focus || Number(query.get("item")) || undefined;
  loadDrafts(principal);
  void launch(requested);
})();
