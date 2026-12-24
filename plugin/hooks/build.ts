import type { T7kbBuild, T7kbStage } from '../types'

/**
 * The t7kb `build` tool under any server name: the plugin's own
 * (`mcp__plugin_t7kb_t7kb__build`), or `mcp__t7kb__build` as `claude mcp add
 * t7kb` registers it.
 */
export const BUILD_TOOL = /^mcp__.*t7kb.*__build$/

/** One stage's result, as internal/build's StageResult writes it. */
type StageResult = {
  name: string
  ok: boolean
  seconds: number
  errors?: string[] | null
  warnings?: string[] | null
  missing?: string[] | null
}

/** A stage's settings and times, as internal/build's StagePlan writes them. */
export type StagePlan = {
  name: string
  args?: Record<string, string> | null
  last_seconds?: number
  started?: string
  pid?: number
  alive?: boolean
}

/** A stage's settings in words: a switch by its name, any other by its value. */
function settingsText(args: Record<string, string> | null | undefined): string {
  return Object.keys(args ?? {})
    .sort()
    .map(k => (args?.[k] === 'true' ? k : args?.[k]))
    .join(', ')
}

/** A build's state, as `t7kb build <name> --status` prints it (internal/build's State). */
export type BuildState = {
  target: string
  started: string
  planned?: string[] | null
  /** Each planned stage's settings and times; missing from an older t7kb's. */
  plan?: StagePlan[] | null
  running?: string
  done: boolean
  lost?: boolean
  report?: { ok: boolean; failed_stage?: string; cancelled?: boolean; stages?: StageResult[] | null }
}

const RFC3339 = /^(\d{4})-(\d\d)-(\d\d)T(\d\d):(\d\d):(\d\d)(?:\.(\d+))?(Z|([+-])(\d\d):(\d\d))$/

/** Milliseconds since the epoch of a Go time as JSON writes it; null when it isn't one. */
export function parseTime(s: string | undefined): number | null {
  const m = s ? RFC3339.exec(s) : null
  if (!m) return null
  const [, y = '', mo = '', d = '', h = '', mi = '', sec = '', frac = '0', zone, sign, oh = '0', om = '0'] = m
  const ms = Number(frac.padEnd(3, '0').slice(0, 3))
  const utc = Date.UTC(+y, +mo - 1, +d, +h, +mi, +sec, ms)
  if (zone === 'Z') return utc
  const offset = (+oh * 60 + +om) * 60_000
  return sign === '+' ? utc - offset : utc + offset
}

const count = (list: readonly unknown[] | null | undefined) => list?.length ?? 0

/** The followed build once its state is read at `nowMs`. */
export function toBuild(s: BuildState, nowMs: number, base: T7kbBuild): T7kbBuild {
  const ended = s.report?.stages ?? []
  const names = [...(s.planned ?? [])]
  for (const r of ended) if (!names.includes(r.name)) names.push(r.name)
  const endedSeconds = ended.reduce((sum, r) => sum + r.seconds, 0)
  const startedMs = parseTime(s.started) ?? nowMs
  const stages = names.map((name): T7kbStage => {
    const r = ended.find(one => one.name === name)
    const plan = s.plan?.find(one => one.name === name)
    const known = {
      name,
      settings: settingsText(plan?.args),
      lastSeconds: plan?.last_seconds ?? null,
      startedMs: parseTime(plan?.started),
      isGone: false,
    }
    if (r) {
      return {
        ...known,
        state: r.ok ? 'done' : 'failed',
        seconds: r.seconds,
        errors: count(r.errors),
        warnings: count(r.warnings),
        missing: count(r.missing),
      }
    }
    const isRunning = !s.done && s.running === name
    const sinceMs = known.startedMs ?? startedMs + endedSeconds * 1000
    return {
      ...known,
      isGone: isRunning && plan?.pid !== undefined && plan.alive !== true,
      state: isRunning ? 'running' : 'planned',
      seconds: isRunning ? Math.max(0, (nowMs - sinceMs) / 1000) : null,
      errors: 0,
      warnings: 0,
      missing: 0,
    }
  })
  return {
    ...base,
    isStarted: true,
    polledMs: nowMs,
    stages,
    isDone: s.done,
    isLost: s.lost === true,
    isCancelled: s.report?.cancelled === true,
    isOk: s.done && s.report?.ok === true,
    totalSeconds: s.done ? endedSeconds : Math.max(0, (nowMs - startedMs) / 1000),
  }
}

/** A stage's mark: its state as a shape, so color is never the only cue. */
export const MARK: Record<T7kbStage['state'], string> = {
  // text glyphs: the heavy ✔ and ✘ draw as two-column emoji in some terminals
  done: '✓',
  failed: '✗',
  running: '●',
  planned: '○',
}

/** A stage's seconds at `nowMs`: a running one counts on from the last read. */
export function liveSeconds(s: T7kbStage, b: T7kbBuild, nowMs: number): number {
  const seconds = s.seconds ?? 0
  return s.state === 'running' ? seconds + Math.max(0, nowMs - b.polledMs) / 1000 : seconds
}

/** 62 → "1:02", 3725 → "1:02:05". */
export function clock(seconds: number): string {
  const s = Math.floor(seconds)
  const two = (n: number) => String(n).padStart(2, '0')
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  return h > 0 ? `${h}:${two(m)}:${two(s % 60)}` : `${m}:${two(s % 60)}`
}

/** 432 → "7 min 12 s", 45 → "45 s". */
export function duration(seconds: number): string {
  const s = Math.round(seconds)
  const m = Math.floor(s / 60)
  return m > 0 ? `${m} min ${s % 60} s` : `${s} s`
}

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

/** "t7kb build zm_mymap: link ✘ 3 errors", once the build ended or was lost. */
export function finishedText(b: T7kbBuild): string {
  const head = `t7kb build ${b.target}:`
  if (b.isLost) return `${head} stopped before its end`
  const failed = b.stages.find(s => s.state === 'failed')
  if (failed && b.isCancelled) return `${head} cancelled at ${failed.name}`
  if (failed) {
    const why = failed.errors > 0 ? ` ${plural(failed.errors, 'error')}` : ''
    return `${head} ${failed.name} ${MARK.failed}${why}`
  }
  const warnings = b.stages.reduce((n, s) => n + s.warnings, 0)
  const missing = b.stages.reduce((n, s) => n + s.missing, 0)
  const notes = [warnings > 0 && plural(warnings, 'warning'), missing > 0 && `${plural(missing, 'missing asset')}`]
    .filter(Boolean)
    .join(', ')
  return `${head} ${MARK.done} in ${duration(b.totalSeconds)}${notes ? `, ${notes}` : ''}`
}

/** "light medium 1:12 / ~1:14": the running stage, its settings, its time and the last one's. */
export function runningText(s: T7kbStage, b: T7kbBuild, nowMs: number): string {
  const last = s.lastSeconds ? ` / ~${clock(s.lastSeconds)}` : ''
  return `${s.name}${s.settings ? ` ${s.settings}` : ''} ${clock(liveSeconds(s, b, nowMs))}${last}`
}

/** A stage's time in the panel: "1:12 / ~1:14 · since 20:43" while it runs, "~1:14" before. */
export function stageTimeText(s: T7kbStage, b: T7kbBuild, nowMs: number): string {
  const last = s.lastSeconds ? `~${clock(s.lastSeconds)}` : ''
  if (s.state === 'planned') return last
  const time = clock(liveSeconds(s, b, nowMs))
  if (s.state !== 'running') return s.errors > 0 ? `${time}  ${s.errors} errors` : time
  const at = s.startedMs ? new Date(s.startedMs) : null
  const two = (n: number) => String(n).padStart(2, '0')
  const since = at === null ? '' : ` · since ${two(at.getHours())}:${two(at.getMinutes())}`
  return `${time}${last && ` / ${last}`}${since}${s.isGone ? ' · its process has ended' : ''}`
}

/** "t7kb build zm_mymap: light medium 2:10": the followed build, running or ended. */
export function buildText(b: T7kbBuild, nowMs: number): string {
  if (b.isDone || b.isLost) return finishedText(b)
  const running = b.stages.find(s => s.state === 'running')
  if (!running) return `t7kb build ${b.target}: starting`
  return `t7kb build ${b.target}: ${runningText(running, b, nowMs)}`
}

/** What the warning above the prompt starts with, after its mark. */
export const BRAND = 'T7 Companion'

/**
 * The warning above the prompt, for what needs the person to act; null for
 * none. `binary` is the installed t7kb's version (null: not installed),
 * `plugin` the plugin's (null: unknown). A t7kb that isn't installed is said
 * everywhere: the plugin's MCP server runs it in every session.
 */
export function noticeText(binary: string | null, plugin: string | null): string | null {
  if (binary === null) return 't7kb binary is not installed. Run /t7kb:setup-or-update.'
  if (plugin === null || binary === 'dev' || binary === plugin) return null
  return `t7kb binary is ${binary} while plugin version is ${plugin}. Run /t7kb:setup-or-update.`
}

/** A version as `t7kb --version` prints it ("t7kb version 4.1.0"); null for none. */
export function versionOf(stdout: string): string | null {
  return /^t7kb version v?(\S+)/m.exec(stdout)?.[1] ?? null
}

/** A path as Windows compares it: either slash, any case, no slash at the end. */
export function samePathKey(p: string): string {
  return p.replaceAll('\\', '/').toLowerCase().replace(/\/+$/, '')
}

/**
 * Whether a session's tools hold t7kb's twice: the plugin's server's, and a
 * server's of the same binary added by hand with `claude mcp add t7kb`.
 */
export function isServedTwice(tools: readonly string[]): boolean {
  return tools.includes('mcp__plugin_t7kb_t7kb__search') && tools.includes('mcp__t7kb__search')
}

/** The warning for a server registered twice: setup removes the hand one. */
export const TWICE = "t7kb's MCP server runs twice, the plugin's and one added with claude mcp add, so each tool comes twice. Run /t7kb:setup-or-update."

/** The cells of a bar `width` wide: the stages done, the one running, those to come. */
export function barCells(b: T7kbBuild, width: number): { done: number; running: number; planned: number } {
  const total = b.stages.length
  if (total === 0) return { done: 0, running: width, planned: 0 }
  const per = width / total
  const doneStages = b.stages.filter(s => s.state === 'done').length
  const isRunning = b.stages.some(s => s.state === 'running')
  const done = Math.round(doneStages * per)
  const running = isRunning ? Math.round((doneStages + 1) * per) - done : 0
  return { done, running, planned: width - done - running }
}

/**
 * The comet that sweeps the running stage (drawn ▒): denser cells, so their
 * shade, not their color, tells it from the stage under it.
 */
export const COMET = '▓▓███▓▓'

/**
 * The running stage's `n` cells around the comet at `phase`: the cells before
 * it, the part of it on screen (it enters on the left and leaves on the right,
 * two cells a phase), and the cells after it.
 */
export function cometAt(n: number, phase: number): { before: number; comet: string; after: number } {
  if (n <= 0) return { before: 0, comet: '', after: 0 }
  const size = COMET.length
  const lap = n + size
  const head = ((phase * 2) % lap + lap) % lap // the comet's right end, 0..lap-1
  const tail = head - size
  const start = Math.min(n, Math.max(0, tail))
  const end = Math.min(n, head)
  return { before: start, comet: COMET.slice(start - tail, end - tail), after: n - end }
}
