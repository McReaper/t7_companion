/** One stage of a followed build, in the order the build runs them. */
export type T7kbStage = {
  name: string
  state: 'done' | 'failed' | 'running' | 'planned'
  /** How long it took, or has run so far; null while planned. */
  seconds: number | null
  errors: number
  warnings: number
  /** Link: assets looked up, found in no GDT, linked without. */
  missing: number
  /** What it runs with, in words: "medium", "fresh_xpak, english"; "" for nothing asked. */
  settings: string
  /** What it took the last time it ended well with these settings; null when unknown. */
  lastSeconds: number | null
  /** When it started; null while planned, or from a t7kb that doesn't say. */
  startedMs: number | null
  /** Running, but its process has ended: the stage is about to fail. */
  isGone: boolean
}

/** The build the agent started last, as `t7kb build <name> --status` reads it. */
export type T7kbBuild = {
  target: string
  isMod: boolean
  toolsPath: string | null
  /** When the agent's build call began: a state started before it is the previous build's. */
  sinceMs: number
  /** False until the build's own state has been read. */
  isStarted: boolean
  /** When the state was last read: a running stage's seconds count on from there. */
  polledMs: number
  stages: T7kbStage[]
  isDone: boolean
  /** Its process ended before the build did. */
  isLost: boolean
  /** The agent or the person ended it at the stage that failed. */
  isCancelled: boolean
  isOk: boolean
  totalSeconds: number
}

/** One t7kb call as the band and the panel list it. */
export type T7kbCall = {
  id: string
  tool: string
  mark: string
  text: string
  right: string
  isRunning: boolean
  /** What it found, row by row, which the panel unfolds. */
  detail?: { mark: string; text: string; right?: string }[]
}

declare module 'claude-code' {
  interface PluginState {
    /**
     * `notice`: what the person must act on, drawn above the prompt; null for
     * nothing. `watch`: the session hears `t7kb watch`; `watchId`: the id it is
     * listed under among the sessions that watch, which a /clear changes. `twice`: t7kb's MCP
     * server runs twice, the plugin's and one added by hand. `look`: the
     * session wears the BO3 look this plugin set. `glow`: the step the
     * terminal's underlay lights and embers have moved to. `heard`: the watch's
     * last lines; `lookups`: the last searches and their first title, for the
     * panel. `spin`: turns while a t7kb call runs. `activity`: the main turn's
     * t7kb calls, one line each, for the band above the prompt. `history`: the
     * session's, by turn, for the panel. `turnNo`: the main turns so far.
     * `tip`: the tip shown under the prompt. `toggled`: the panel's sections
     * and calls folded or unfolded against their default.
     * `lookAsked`: the BO3 look's question was asked this session, by the
     * plugin's dialog or through the agent.
     */
    't7kb': {
      build: Shaped<T7kbBuild | null>
      notice: Shaped<string | null>
      tick: number
      watch: boolean
      watchId: string | null
      twice: boolean
      look: boolean
      glow: number
      heard: string[]
      lookups: { query: string; top: string | null }[]
      spin: number
      activity: T7kbCall[]
      history: { turn: number; line: T7kbCall }[]
      turnNo: number
      tip: number
      toggled: string[]
      lookAsked: boolean
    }
  }
}
