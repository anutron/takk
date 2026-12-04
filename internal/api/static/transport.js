// Adapt the versioned browser API to the Decide page's presentation model.
globalThis.DecideAPI = (() => {
  async function request(path, { method = 'GET', data, csrf, signal } = {}) {
    const headers = { Accept: 'application/json' };
    if (data !== undefined) headers['Content-Type'] = 'application/json';
    if (csrf) headers['X-CSRF-Token'] = csrf;
    const response = await fetch('/api/v1' + path, {
      method, headers, signal, body: data === undefined ? undefined : JSON.stringify(data),
      credentials: 'same-origin', cache: 'no-store', redirect: 'error',
    });
    const body = await response.json().catch(() => null);
    if (!response.ok || !body) {
      const status = response.status;
      throw Object.assign(Error(body?.message || 'Could not reach the board. Try again.'), {
        status, definitive: status >= 400 && status < 500, unavailable: status === 403,
      });
    }
    return body;
  }

  function item(raw, definition, setup = raw.author_principal === 'board-setup') {
    const fields = raw.fields || {};
    const kind = definition?.key === raw.kind ? definition : null;
    return {
      ...raw,
      setup,
      definition: kind,
      structured: raw.kind === 'decision' ? fields.options : undefined,
      blocking: fields.blocking,
      trigger: fields.trigger,
      trigger_pending: fields.trigger_pending,
      command: fields.command,
      resolution_note: raw.note,
      transitions: (kind?.transitions || []).filter(t => t.from === raw.state && t.roles.includes('human') && (!setup || !['start', 'done', 'dropped'].includes(t.key))),
    };
  }

  async function readBoard(api, board) {
    for (let attempt = 0; attempt < 3; attempt++) {
      let after = 0, cursor, counts, changed = false;
      const raw = [], definitions = new Map();
      do {
        const page = await api('/boards/' + board.id + '/items?include_closed=true&include_deferred=true&include_definitions=true&limit=100&after_id=' + after);
        if (cursor && cursor !== page.cursor) { changed = true; break; }
        cursor = page.cursor;
        counts = page.counts;
        raw.push(...(page.items || []));
        for (const kind of page.definitions || []) definitions.set(kind.key + '/' + kind.version, kind);
        after = page.next_id;
      } while (after);
      if (!changed) {
        const items = raw.map(i => item(i, definitions.get(i.kind + '/' + i.kind_version)));
        return { role: board.id, items, counts, cursor };
      }
    }
    throw Error('Board changed while loading. Try again.');
  }

  async function snapshot(api) {
    const roster = [];
    let after = 0;
    do {
      const page = await api('/boards?limit=100&after_id=' + after);
      roster.push(...(page.boards || []).filter(board => !board.hidden));
      after = page.next_id;
    } while (after);
    if (roster.some(board => Number.isFinite(board.sort_order))) {
      roster.sort((a, b) => (a.sort_order ?? Infinity) - (b.sort_order ?? Infinity) || a.id - b.id);
    }
    const boards = await Promise.all(roster.map(async board => {
      try { return await readBoard(api, board); }
      catch (error) {
        if (error.unavailable) return { role: board.id, unavailable: true, items: [] };
        throw error;
      }
    }));
    const cursors = new Map();
    const rows = [];
    for (const [index, { role, counts, cursor }] of boards.entries()) {
      if (!counts) continue;
      const open = {};
      for (const [kind, count] of Object.entries(counts.by_kind || {})) {
        const tab = category(kind);
        open[tab] = (open[tab] || 0) + count.open;
      }
      const { name, title, parent_board_id, mode } = roster[index];
      rows.push({ board_id: role, name: title || name, parent_board_id, mode, open, deferred: counts.deferred, closed: counts.closed });
      cursors.set(role, cursor);
    }
    return {
      rows, cursors,
      boards: boards.map(({ role, items }) => ({ role, items })),
      unavailable: boards.filter(board => board.unavailable).map(board => board.role),
    };
  }

  const category = kind => globalThis.BoardDecisions.TABS.slice(0, 4).includes(kind) ? kind : 'other';
  const actionID = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, '0')).join('');
  const closes = (item, action) => {
    const transition = item.transitions?.find(t => t.key === action);
    return !!item.definition?.states.some(s => s.key === transition?.to && s.terminal);
  };
  const accepted = (sent, result) => result?.receipt?.action_id === sent.action_id &&
    result.item_id === sent.item_id && result.action_id === sent.action_id;

  return { request, item, snapshot, category, actionID, closes, accepted };
})();
