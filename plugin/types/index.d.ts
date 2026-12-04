export type Status = {
  /** Items still open on the board. */
  open: number
  /** Answers waiting in the inbox, not yet acknowledged by the agent. */
  answered: number
  /** The last poll failed; counts are from the previous one. */
  isOffline: boolean
}

declare module 'claude-code' {
  interface PluginState {
    takk: {
      status: Status | null
      /** Notice IDs a wake was already attempted for, newest last. */
      woken: number[]
      /** The load that owns wakes; an older load's late callback stands down. */
      boot: string
    }
  }
}
