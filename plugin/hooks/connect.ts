// The only file that names the product: environment variables and the data
// directory layout. Keep it in step with internal/brand and cmd/takk/init.go
// (see the rename checklist in the README). Each `$` helper is a top-level
// function declaration, which is what `claude plugin validate` follows.
import type { Hook } from 'claude-code'
import { projectName, type Poll } from './wake'

type Engine = Parameters<Hook<'session.start'>>[0]

export const HTTP_TIMEOUT_MS = 2_000

export type Connection = { base: string; token: string; boardId: number }

export type PaneItem = {
  id: number
  kind: string
  kind_version: number
  subject: string
  terminal: boolean
  deferred_at?: string
}

export type PaneSnapshot = {
  items: PaneItem[]
  definitions?: { key: string; version: number; label: string }[]
  next_id?: number
}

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
  if (dir) return readText($, `${dir}/tokens/${project}.token`)
  const home = await $.env.get('HOME')
  const { platform } = await $.session.info()
  const root = platform === 'macos'
    ? home && `${home}/Library/Application Support`
    : (await $.env.get('XDG_CONFIG_HOME')) || (home && `${home}/.config`)
  return root ? readText($, `${root}/takk/tokens/${project}.token`) : undefined
}

export async function request(
  $: Engine,
  base: string,
  token: string,
  method: string,
  path: string,
  body?: unknown,
): Promise<unknown> {
  const response = await $.http.fetch(`${base}/api/v1${path}`, {
    method,
    headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
    timeoutMs: HTTP_TIMEOUT_MS,
    redirect: 'manual',
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  })
  if (!response.ok) throw new Error(`board unreachable (${response.status})`)
  return response.text ? JSON.parse(response.text) : {}
}

export async function connect($: Engine): Promise<Connection> {
  const token = await findToken($)
  if (!token) throw new Error('no board credential')
  const base = await baseUrl($)
  const board = (await request($, base, token, 'POST', '/boards/resolve', {})) as { id?: unknown }
  if (typeof board.id !== 'number') throw new Error('board did not resolve')
  return { base, token, boardId: board.id }
}

export async function paneSnapshot($: Engine): Promise<PaneSnapshot> {
  const conn = await connect($)
  return await request($, conn.base, conn.token, 'GET',
    `/boards/${conn.boardId}/items?include_closed=true&include_deferred=true&include_definitions=true&limit=100`) as PaneSnapshot
}

export async function setWakeClaim($: Engine, conn: Connection, claim: string, ids: number[], release: boolean): Promise<boolean> {
  const result = await request($, conn.base, conn.token, 'POST', '/inbox/wake-claim', {
    board_id: conn.boardId, notice_ids: ids, claim, release,
  }) as { changed?: number }
  return typeof result.changed === 'number' && result.changed > 0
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
  const notices = inbox.notices.flatMap(n => typeof n?.id === 'number' ? [{ id: n.id, claimed: n.wake_claimed === true }] : [])
  return { counts: { open }, notices }
}

export async function healthy($: Engine): Promise<boolean> {
  try {
    const response = await $.http.fetch(`${await baseUrl($)}/healthz`, { timeoutMs: HTTP_TIMEOUT_MS, redirect: 'manual' })
    return response.status === 204
  } catch {
    return false
  }
}
