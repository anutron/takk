// The only file that names the product: environment variables and the data
// directory layout. Keep it in step with internal/brand and cmd/takk/init.go
// (see the rename checklist in the README). Each `$` helper is a top-level
// function declaration, which is what `claude plugin validate` follows.
import type { Hook } from 'claude-code'
import { projectName, type Poll } from './wake'

type Engine = Parameters<Hook<'session.start'>>[0]

export const HTTP_TIMEOUT_MS = 2_000

export type Connection = { base: string; token: string; boardId: number }

async function readText($: Engine, path: string): Promise<string | undefined> {
  try {
    const text = (await $.fs.read(path)).trim()
    return text === '' ? undefined : text
  } catch {
    return undefined
  }
}

export async function baseUrl($: Engine): Promise<string> {
  const port = (await $.env.get('TAKK_PORT')) || '7337'
  return `http://127.0.0.1:${/^\d{1,5}$/.test(port) ? port : '7337'}`
}

/** Mirrors resolveToken in cmd/takk/init.go. Never logged or stored. */
export async function findToken($: Engine): Promise<string | undefined> {
  const direct = await $.env.get('TAKK_TOKEN')
  if (direct) return direct
  const file = await $.env.get('TAKK_TOKEN_FILE')
  if (file) return readText($, file)
  const project = projectName(await $.session.cwd())
  if (!project) return undefined
  const dir = await $.env.get('TAKK_DATA_DIR')
  const home = await $.env.get('HOME')
  const xdg = await $.env.get('XDG_CONFIG_HOME')
  const roots = [
    ...(dir ? [dir] : []),
    ...(home ? [`${home}/Library/Application Support/takk`] : []),
    ...(xdg ? [`${xdg}/takk`] : []),
    ...(home ? [`${home}/.config/takk`] : []),
  ]
  for (const root of roots) {
    const found = await readText($, `${root}/tokens/${project}.token`)
    if (found) return found
  }
  return undefined
}

export async function request(
  $: Engine,
  base: string,
  token: string,
  method: string,
  path: string,
  body?: unknown,
): Promise<unknown> {
  const response = await Promise.race([
    $.http.fetch(`${base}/api/v1${path}`, {
      method,
      headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
      ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    }),
    $.clock.sleep(HTTP_TIMEOUT_MS).then(() => undefined),
  ])
  if (!response?.ok) throw new Error(`board unreachable (${response?.status ?? 'timeout'})`)
  return response.text ? JSON.parse(response.text) : {}
}

export async function connect($: Engine, cached: Connection | undefined): Promise<Connection> {
  if (cached) return cached
  const token = await findToken($)
  if (!token) throw new Error('no board credential')
  const base = await baseUrl($)
  const board = (await request($, base, token, 'POST', '/boards/resolve', {})) as { id?: unknown }
  if (typeof board.id !== 'number') throw new Error('board did not resolve')
  return { base, token, boardId: board.id }
}

/** Counts and pending notices. Throws when the board cannot be reached. */
export async function pollBoard($: Engine, conn: Connection): Promise<Poll> {
  const items = (await request($, conn.base, conn.token, 'GET', `/boards/${conn.boardId}/items?limit=1`)) as {
    counts?: { open?: unknown }
  }
  const inbox = (await request($, conn.base, conn.token, 'GET', `/inbox?board_id=${conn.boardId}&limit=100`)) as {
    notices?: unknown
  }
  const open = items.counts?.open
  if (typeof open !== 'number' || !Array.isArray(inbox.notices)) throw new Error('unexpected board response')
  const notices = inbox.notices.flatMap(n => (typeof (n as { id?: unknown })?.id === 'number' ? [{ id: (n as { id: number }).id }] : []))
  return { counts: { open }, notices }
}

export async function healthy($: Engine): Promise<boolean> {
  try {
    const response = await Promise.race([
      $.http.fetch(`${await baseUrl($)}/healthz`),
      $.clock.sleep(HTTP_TIMEOUT_MS).then(() => undefined),
    ])
    return response !== undefined && response.status < 500
  } catch {
    return false
  }
}
