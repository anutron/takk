// Board mod: a counts band, `/board`, and an idle wake when a human answers.
//
// Every hook passes through to `next` and never throws: a stopped service, a
// missing credential or any bug here must not change how the session behaves.
// `$` only goes to top-level function declarations, which is what
// `claude plugin validate` follows. No hook awaits delivery: polling is a
// single-flight timer, and the wake is a fixed hint, never human text.
import { atom, read, update } from 'claude-code'
import type { Hook, Register } from 'claude-code'
import type { Status } from '../types'
import { connect, healthy, pollBoard, type Connection } from './connect'
import { POLL_MS, Waker, type WakeEnv } from './wake'

type Engine = Parameters<Hook<'session.start'>>[0]

const status = atom({ plugin: 'takk', key: 'status' } as const, null)
const woken = atom({ plugin: 'takk', key: 'woken' } as const, [])
const owner = atom({ plugin: 'takk', key: 'boot' } as const, '')

/** Everything one load keeps; a hot reload makes a fresh one. */
type Mod = {
  readonly boot: string
  isBusy: boolean
  /** Tool calls in flight. A permission dialog holds one open. */
  calls: number
  conn: Connection | undefined
  waker: Waker | undefined
  timer: { cancel(): void } | undefined
  isSpawning: boolean
}

function newMod(): Mod {
  return {
    boot: Math.random().toString(36).slice(2, 10) + Math.random().toString(36).slice(2, 6),
    isBusy: false,
    calls: 0,
    conn: undefined,
    waker: undefined,
    timer: undefined,
    isSpawning: false,
  }
}

function envFor($: Engine, m: Mod): WakeEnv {
  return {
    poll: async () => {
      try {
        m.conn = await connect($, m.conn)
        return await pollBoard($, m.conn)
      } catch (error) {
        // Resolve again next time: the credential or board may have changed.
        m.conn = undefined
        throw error
      }
    },
    isIdle: async () => {
      if (m.isBusy || m.calls > 0) return false
      const box = await $.prompt.read()
      return box.text === ''
    },
    submit: async text => {
      const result = await $.prompt.submit({ text })
      return result.drop === undefined
    },
    isCurrent: async () => (await read($, owner)) === m.boot,
    now: () => Date.now(),
    publish: async s => {
      await update($, status, () => s satisfies Status)
    },
    loadWoken: async () => (await read($, woken)) ?? [],
    saveWoken: async ids => {
      await update($, woken, () => ids)
    },
  }
}

async function safe(work: () => Promise<unknown>): Promise<void> {
  try {
    await work()
  } catch {
    // fail open
  }
}

async function start($: Engine, m: Mod): Promise<void> {
  await update($, owner, () => m.boot)
  if ((await $.env.get('TAKK_AUTOSTART')) === '1') await safe(() => startService($, m))
  m.waker = new Waker(envFor($, m))
  m.timer?.cancel()
  const waker = m.waker
  m.timer = $.clock.every(POLL_MS, () => {
    void safe(() => waker.tick())
  })
  $.clock.after(0, () => {
    void safe(() => waker.tick())
  })
}

/** Starts the service for this session's life when nothing answers. */
async function startService($: Engine, m: Mod): Promise<string> {
  if (await healthy($)) return 'The board service is already running.'
  if (m.isSpawning) return 'The board service is starting.'
  m.isSpawning = true
  void (async () => {
    try {
      for await (const _ of $.process.spawn({ argv: ['takk', 'serve'] })) {
        // Drain output; the child lives as long as this loop and the module.
      }
    } catch {
      // takk is not installed or exited; /board status will say so.
    } finally {
      m.isSpawning = false
    }
  })()
  return 'Starting the board service for this session.'
}

async function boardCommand($: Engine, m: Mod, args: string): Promise<string> {
  const word = args.trim().split(/\s+/)[0] ?? ''
  if (word === 'start') return startService($, m)
  const s = await read($, status)
  if (!s) return 'No board status yet. Run takk init in this project, then reload.'
  const line = `${s.open} open, ${s.answered} answered${s.isOffline ? ' (board unreachable, showing the last counts)' : ''}`
  return s.answered > 0 ? `${line}. Ask me to check the board for answers.` : line
}

export const register: Register = on => {
  const m = newMod()

  on('session.start', async ($, e, next) => {
    await safe(() => $.command.register({ name: 'board', description: 'Show board counts, or start the board service' }))
    await safe(() => start($, m))
    return next(e)
  })

  on('turn.start', ($, e, next) => {
    if (e.agentId === undefined) m.isBusy = true
    return next(e)
  })

  on('turn.complete', async ($, e, next) => {
    if (e.agentId === undefined) {
      m.isBusy = false
      m.calls = 0
      const waker = m.waker
      if (waker) $.clock.after(0, () => void safe(() => waker.tick()))
    }
    return next(e)
  })

  on('tool.call', async ($, e, next) => {
    m.calls += 1
    try {
      return await next(e)
    } finally {
      m.calls = Math.max(0, m.calls - 1)
    }
  }).catch(($, e, next) => next(e))

  on('command.run', { command: 'board' }, async ($, e) => ({ text: await boardCommand($, m, e.args) }))

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    const s = await read($, status)
    if (e.props.hasSurvey || !s) return next(e)
    const { Box, Text } = $.ui.resolve(e)
    return (
      <Box>
        <Text dimColor>board: {s.open} open </Text>
        <Text color={s.answered > 0 ? 'warning' : undefined} bold={s.answered > 0}>
          {s.answered} answered
        </Text>
        {s.isOffline ? <Text color="warning"> ⚠ offline</Text> : null}
      </Box>
    )
  })
}
