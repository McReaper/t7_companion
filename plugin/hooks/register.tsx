import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register, ThemeResult, Timer } from 'claude-code'

import type { T7kbBuild } from '../types'
import {
  BRAND,
  BUILD_TOOL,
  buildText,
  finishedText,
  isServedTwice,
  samePathKey,
  barCells,
  cometAt,
  noticeText,
  TWICE,
  parseTime,
  toBuild,
  versionOf,
  runningText,
} from './build'
import type { BuildState } from './build'
import { lookTerminal } from './terminal-look'
import { cards, parseHits, textOf } from './cards'
import { panel, tipsFor } from './panel'
import { doneLine, runningLine, SPIN, T7KB_TOOL } from './activity'
import { LOOK, ORANGE, PLAIN_LOOK, SCENE, SCENE_NAME, TERMINAL_ORANGE, UNPAINTED } from './look'
import {
  GAME_TOOL,
  SHELL_TOOL,
  TEXT_EDIT_TOOL,
  WAKE,
  WATCH_ENV,
  answeredMap,
  claimantOf,
  commandClaims,
  endedBuild,
  gdtEditAdvice,
  hearerOf,
  isGameCommand,
  isGameSkill,
  isStageStart,
  mapEditAdvice,
  ownerOfFile,
  parseSaid,
  sessionOf,
  splitLines,
  toolClaims,
  watchMessage,
  withClaims,
  withoutStart,
} from './watch'
import type { Said } from './watch'

const POLL_MS = 3000
// The comet sweeps the running stage, and its time counts on, at each tick.
const TICK_MS = 250
// The bar takes the band's width left by its text, never under this.
const MIN_BAR_CELLS = 10
// A started build's own process writes its state within seconds: past this,
// the call started none.
const GIVE_UP_MS = 60_000
// The build's start is another process's reading of the clock.
const SLACK_MS = 2000
// Lines the watch says together reach the agent as one message.
const GATHER_MS = 500

const notice = atom({ plugin: 't7kb', key: 'notice' } as const, null, { shape: 'notice-1' })
// Change the tag when T7kbBuild's fields change, here and in terminal-look.tsx:
// it declines what an earlier version stored, which outlives a reload.
const followed = atom({ plugin: 't7kb', key: 'build' } as const, null, { shape: 'build-2' })
// Whether this session works on the game, its builds or Radiant: from then on
// it hears `t7kb watch`, after a reload too.
const watching = atom({ plugin: 't7kb', key: 'watch' } as const, false)
// The id the session is listed under among the sessions that watch: a /clear
// or a /resume goes on in the same process under another.
const watchId = atom({ plugin: 't7kb', key: 'watchId' } as const, null)
// The watch's last lines and the last searches, for the T7 Companion panel.
const heardLog = atom({ plugin: 't7kb', key: 'heard' } as const, [])
const lookups = atom({ plugin: 't7kb', key: 'lookups' } as const, [])
// Turns while a knowledge-base call runs: the cards' running marks redraw.
const spin = atom({ plugin: 't7kb', key: 'spin' } as const, 0)
const SPIN_MS = 150
// The main turn's t7kb calls, one line each: the band lists them while Claude
// works, and lets them go once it has answered.
const activity = atom({ plugin: 't7kb', key: 'activity' } as const, [])
const ACTIVITY_KEPT = 40
// The session's t7kb calls, by turn, for the panel; and the turn's number.
const history = atom({ plugin: 't7kb', key: 'history' } as const, [])
const turnNo = atom({ plugin: 't7kb', key: 'turnNo' } as const, 0)
const HISTORY_KEPT = 80
// Which tip the line under the prompt shows: the next one every TIP_MS.
const tipAt = atom({ plugin: 't7kb', key: 'tip' } as const, 0)
const TIP_MS = 30_000
const ACTIVITY_SHOWN = 8
// Counts the seconds while a build runs: the drawings that read it redraw.
const tick = atom({ plugin: 't7kb', key: 'tick' } as const, 0)
// t7kb's tools come from the plugin's server and from one added by hand.
const twice = atom({ plugin: 't7kb', key: 'twice' } as const, false)
// Whether this session wears the BO3 look this plugin set: turned off, the
// look it set is taken away, and nobody else's.
const looking = atom({ plugin: 't7kb', key: 'look' } as const, false)
// Whether the look's question was asked this session, either way: once a
// session, a reload of the plugin included.
const lookAsked = atom({ plugin: 't7kb', key: 'lookAsked' } as const, false)

type BuildArgs = { name?: unknown; status?: unknown; wait?: unknown; cancel?: unknown; mod?: unknown; tools_path?: unknown }

// The module's own state: a reload starts it over, the atoms stay.
const live: {
  timer: Timer | undefined
  ticker: Timer | undefined
  isPolling: boolean
  /** `t7kb watch` runs, the module's child: it ends with the module. */
  isWatching: boolean
  /** The lines heard, gathered for one message. */
  heard: Said[]
  isGathering: boolean
  /** The main loop's running turn; undefined while the session is idle. */
  turn: string | undefined
  /** Lines added to the running turn that no request of it has carried yet. */
  unread: string[]
  /** The maps whose build the agent waited for: their report is its answer. */
  reported: Set<string>
  /** The maps edited as text that the agent was told about. */
  advised: Set<string>
  /** Knowledge-base calls running, and the timer turning their marks. */
  kbRunning: number
  spinner: Timer | undefined
  /** Moves the line under the prompt to its next tip. */
  tipper: Timer | undefined
} = {
  timer: undefined,
  ticker: undefined,
  isPolling: false,
  isWatching: false,
  heard: [],
  isGathering: false,
  turn: undefined,
  unread: [],
  reported: new Set(),
  advised: new Set(),
  kbRunning: 0,
  spinner: undefined,
  tipper: undefined,
}

async function binary($: EngineInterface): Promise<string> {
  const pinned = await $.env.get('T7KB_BIN')
  if (pinned) return pinned
  const local = await $.env.get('LOCALAPPDATA')
  return local ? `${local}\\t7kb\\t7kb.exe` : 't7kb'
}

async function readVersion($: EngineInterface): Promise<string | null> {
  try {
    const ran = await $.process.run([await binary($), '--version'], { timeoutMs: 10_000 })
    return versionOf(ran.stdout)
  } catch {
    return null
  }
}

// The plugin's version, from its own manifest, as binary-version.sh reads it.
async function pluginVersion($: EngineInterface): Promise<string | null> {
  try {
    const manifest = (await $.fs.read(`${$.plugin.root}/.claude-plugin/plugin.json`)) as string
    return (JSON.parse(manifest) as { version?: string }).version ?? null
  } catch {
    return null
  }
}

async function readState($: EngineInterface, b: T7kbBuild): Promise<BuildState | null> {
  const argv = [await binary($), 'build', b.target, '--status']
  if (b.isMod) argv.push('--mod')
  if (b.toolsPath) argv.push('--tools-path', b.toolsPath)
  try {
    const ran = await $.process.run(argv, { timeoutMs: 20_000 })
    return ran.exitCode === 0 ? (JSON.parse(ran.stdout) as BuildState) : null
  } catch {
    return null // t7kb missing or slow: the next period tries again
  }
}

function stop(): void {
  live.timer?.cancel()
  live.timer = undefined
  live.ticker?.cancel()
  live.ticker = undefined
}

async function poll($: EngineInterface): Promise<void> {
  if (live.isPolling) return
  live.isPolling = true
  try {
    const b = await read($, followed)
    if (!b || b.isDone || b.isLost) {
      stop()
      return
    }
    const now = await $.clock.now()
    const state = await readState($, b)
    const started = state ? parseTime(state.started) : null
    if (!state || started === null || started < b.sinceMs - SLACK_MS) {
      // no state yet, or the previous build's
      if (now - b.sinceMs > GIVE_UP_MS) {
        stop()
        await update($, followed, () => null)
      }
      return
    }
    const seen = toBuild(state, now, b)
    await update($, followed, () => seen)
    if (seen.isDone || seen.isLost) {
      stop()
      $.ui.toast(finishedText(seen), { timeoutMs: 10_000 })
    }
  } finally {
    live.isPolling = false
  }
}

function follow($: EngineInterface): void {
  stop()
  live.timer = $.clock.every(POLL_MS, () => void poll($))
  live.ticker = $.clock.every(TICK_MS, () => void update($, tick, n => n + 1))
  void poll($)
}

// Every session's watch hears the whole machine: its builds, its Radiants, its
// game. What each session works on is listed in the plugin's store, which every
// session shares: a line goes to the one it concerns alone (hearerOf), and the
// others keep it for the panel. A session that ends leaves the list, so the one
// before it is told again.
const WATCHERS = 'watchers'

function entriesOf(value: unknown): string[] {
  return Array.isArray(value) ? value.filter((entry): entry is string => typeof entry === 'string') : []
}

// Edits the list where it stands, again if another session wrote it meanwhile;
// `id` is this session's, already in place of the one it was listed under.
async function editWatchers($: EngineInterface, edit: (entries: string[], id: string) => string[]): Promise<void> {
  try {
    const id = await $.session.id()
    const was = await read($, watchId)
    for (let tries = 0; tries < 3; tries++) {
      const held = await $.store.get(WATCHERS, { isVersioned: true })
      const entries = entriesOf(held.value)
      const isRenamed = was !== null && was !== id && entries.some(entry => sessionOf(entry) === was)
      const renamed = isRenamed
        ? entries
            .filter(entry => sessionOf(entry) !== id)
            .map(entry => (sessionOf(entry) === was ? id + entry.slice(was.length) : entry))
        : entries
      const edited = edit(renamed, id)
      const isSaved =
        edited.join('\n') === entries.join('\n') ||
        (await $.store.set(WATCHERS, edited, { ifVersion: held.version })).isSet
      if (isSaved) {
        const listed = edited.includes(id) ? id : null
        if (listed !== was) await update($, watchId, () => listed)
        return
      }
    }
  } catch (err) {
    $.ui.log(`t7kb watch: could not edit the sessions that watch: ${String(err)}`, { to: 'debug' })
  }
}

/**
 * This session works on `keys`, and on the game: it is told of them from now
 * on. Resolves to those another session, or none, was told of until then.
 */
async function claimWatch($: EngineInterface, keys: readonly string[]): Promise<string[]> {
  let won: string[] = []
  await editWatchers($, (entries, id) => {
    won = keys.filter(key => claimantOf(entries, key) !== id)
    return withClaims(entries, id, keys)
  })
  return won
}

// The lines that are this session's to hear. An empty list, or the store
// unread: every session that watches is told.
async function toldHere($: EngineInterface, heard: readonly Said[]): Promise<string[]> {
  let isMine = (_: Said) => true
  try {
    const entries = entriesOf(await $.store.get(WATCHERS))
    const ids = [undefined, await $.session.id(), await read($, watchId)]
    isMine = said => ids.includes(hearerOf(entries, said.about))
  } catch {
    // told
  }
  return heard.filter(isMine).map(said => said.line)
}

// Idle, a prompt, which starts a turn. Mid-turn, a row the agent reads with
// its next request, which a prompt would only reach after the turn.
async function tell($: EngineInterface): Promise<void> {
  const lines = await toldHere($, live.heard.splice(0))
  if (lines.length === 0) return
  const text = watchMessage(lines)
  try {
    if (live.turn !== undefined) {
      const added = await $.session.append({ message: { type: 'user', content: [{ type: 'text', text }] } })
      if (added.deny === undefined) {
        live.unread.push(...lines)
        return
      }
    }
    await $.prompt.submit({ text })
  } catch (err) {
    $.ui.log(`t7kb watch: could not tell the agent: ${String(err)}`, { to: 'debug' })
  }
}

function hear($: EngineInterface, text: string): void {
  const said = parseSaid(text)
  const line = said.line
  const ended = endedBuild(line)
  if (ended !== null && live.reported.delete(ended.toLowerCase())) return
  void update($, heardLog, log => [...log, line].slice(-20))
  if (isStageStart(line)) return
  live.heard.push(said)
  if (live.isGathering) return
  live.isGathering = true
  $.clock.after(GATHER_MS, () => {
    live.isGathering = false
    void tell($)
  })
}

// `t7kb watch` for the rest of the session, as the module's child: Claude Code
// stops it with the session. What it writes on stderr, its own errors, the
// agent hears too.
async function watch($: EngineInterface): Promise<void> {
  if (live.isWatching) return
  live.isWatching = true
  // spawn cuts a Windows path at `\t`: forward slashes
  const argv = [(await binary($)).replaceAll('\\', '/'), 'watch']
  let rest = ''
  try {
    for await (const { text } of $.process.spawn({ argv, env: WATCH_ENV })) {
      const split = splitLines(rest, text)
      rest = split.rest
      for (const line of split.lines) hear($, line)
    }
    if (rest.trim() !== '') hear($, rest)
  } catch {
    hear($, "t7kb watch can't start: t7kb isn't installed. /t7kb:setup-or-update installs it.")
  } finally {
    live.isWatching = false
  }
}

async function wantWatch($: EngineInterface, keys: readonly string[] = []): Promise<string[]> {
  const won = await claimWatch($, keys)
  await update($, watching, () => true)
  void watch($)
  return won
}

// A call that works on `keys`: claimed before it runs, as the watch may speak of
// them meanwhile. Refused, it started no build: the one that runs stays its
// starter's, this session's own too. A command line may fail after it started
// one: its end goes by its map then, which this session has just worked on.
async function working<Done extends { deny?: string; isError?: boolean }>(
  $: EngineInterface,
  keys: readonly string[],
  call: () => Promise<Done>,
): Promise<Done> {
  const won = await wantWatch($, keys)
  const done = await call()
  if (done.deny !== undefined || done.isError === true) {
    await editWatchers($, (entries, id) => withoutStart(entries, id, won))
  }
  return done
}

// The session's tools, its MCP servers' once connected, which a turn's start
// reads again: a server registered twice shows there.
async function checkTwice($: EngineInterface): Promise<void> {
  try {
    const isTwice = isServedTwice((await $.tool.list()).map(tool => tool.name))
    if (isTwice !== (await read($, twice))) await update($, twice, () => isTwice)
  } catch {
    // the next turn tries again
  }
}

// The BO3 look, which the desktop and mobile apps draw; the terminal draws
// none, and shows it on the build bar alone.
async function applyLook($: EngineInterface, isOn: boolean): Promise<ThemeResult | string | null> {
  try {
    if (!isOn) {
      if (await read($, looking)) {
        await $.theme.clear()
        await update($, looking, () => false)
      }
      return null
    }
    if (UNPAINTED !== null) $.ui.log(`BO3 look: ${UNPAINTED}`, { to: 'debug' })
    let set
    try {
      set = await $.theme.set(LOOK)
    } catch (err) {
      // a build that doesn't take the conversation's style: the rest of it
      $.ui.log(`BO3 look without its style: ${String(err)}`, { to: 'debug' })
      set = await $.theme.set(PLAIN_LOOK)
    }
    await update($, looking, () => true)
    // set before any app attached, it stands, and draws once one does
    return set
  } catch (err) {
    $.ui.log(`BO3 look not set: ${String(err)}`, { to: 'debug' })
    return String(err)
  }
}

// The look is off until the person asks for it, so a session asks them once,
// and again at each start until they answer; the answer is kept in the
// plugin's store, which every session shares. In the terminal the plugin asks
// in Claude Code's own dialog as the session opens. The desktop app draws no
// question a plugin asks, only the model's: there the agent is told, with the
// first message, to ask before it answers, and the plugin reads the answer as
// the question returns. Each question says what the look does where it is
// asked.
const LOOK_ANSWER = 'look-answer'
const LOOK_HEADER = 'BO3 look'
export const TERMINAL_QUESTION =
  't7kb can give Claude Code Black Ops III\'s look. In the terminal: the T7 Companion logo when a session opens, orange marks on your messages, Claude\'s replies and code blocks, the game\'s words while Claude works ("Rolling the mystery box", "Survived for 9s"), an orange build bar, and in full screen a grid of dots with embers rising across it. In the desktop app: the game\'s colors and a dark grid with embers behind the conversation. You can change it any time in /config (search t7kb). Turn on the BO3 look?'
export const APP_QUESTION =
  "t7kb can give Claude Code Black Ops III's look. In the desktop app: the menus' gunmetal and orange (grey and a burnt orange in light mode), a dark grid with a faint glow and a few embers behind the conversation, and your messages and Claude's replies framed like the menus' panels; the mobile app shows the grid alone. In the terminal: orange marks on the conversation, the game's words while Claude works and an orange build bar. You can change it any time in /config (search t7kb). Turn on the BO3 look?"
export const LOOK_CHOICES = ['Turn it on', "No, keep Claude Code's look"] as const
export const LOOK_NOTE = `The t7kb plugin's BO3 look is off, and the user has not said yet whether they want it. Before you answer this message, ask them once with AskUserQuestion, word for word: header "${LOOK_HEADER}", question "${APP_QUESTION}", options "${LOOK_CHOICES[0]}" and "${LOOK_CHOICES[1]}", with no description. The plugin reads the answer and turns the look on itself: change no setting. Then go on with their message. Where AskUserQuestion is not available, do not ask.`

/** Keeps a yes or a no to the look's question, and turns the look on for a yes. */
async function keepLookAnswer($: EngineInterface, answer: unknown): Promise<void> {
  // a dialog closed, or an answer typed in other words: asked again next session
  if (answer !== LOOK_CHOICES[0] && answer !== LOOK_CHOICES[1]) return
  const isOn = answer === LOOK_CHOICES[0]
  // kept before the option changes, as that reloads the plugin; the reloaded
  // one sets the look at its start
  await $.store.set(LOOK_ANSWER, isOn)
  if (!isOn) return
  const { deny } = await $.config.set({ key: 't7kb.bo3_look', value: true })
  if (deny !== undefined) $.ui.log(`BO3 look not turned on: ${deny}`, { to: 'debug' })
}

/** The terminal's question, asked by the plugin as the session opens. */
async function offerLook($: EngineInterface): Promise<void> {
  try {
    if ((await $.store.get(LOOK_ANSWER)) !== undefined || (await read($, lookAsked))) return
    await update($, lookAsked, () => true)
    let answer: string
    try {
      answer = await $.ui.ask(TERMINAL_QUESTION, { options: LOOK_CHOICES, header: LOOK_HEADER })
    } catch {
      return // dismissed: asked again at the next start
    }
    await keepLookAnswer($, answer)
  } catch (err) {
    $.ui.log(`BO3 look not offered: ${String(err)}`, { to: 'debug' })
  }
}

type AskedQuestion = { question?: unknown; header?: unknown }

/** The answer to the look's question among an AskUserQuestion call's, if it asked it. */
function lookAnswerOf(questions: unknown, answers: unknown): unknown {
  const asked = Array.isArray(questions) ? (questions as AskedQuestion[]).find(q => q.header === LOOK_HEADER) : undefined
  if (asked === undefined || typeof asked.question !== 'string') return undefined
  return (answers as Record<string, unknown> | undefined)?.[asked.question]
}

/** What `/t7kb:look` answers: where the session draws, and what the look got. */
export function lookReport(surfaces: readonly string[], set: ThemeResult | string | null): string {
  const where = surfaces.length === 0 ? 'no surface' : surfaces.join(', ')
  const got =
    set === null
      ? 'the BO3 look is off (/config, search t7kb)'
      : typeof set === 'string'
        ? `the BO3 look could not be set: ${set}`
        : set.isDrawn
          ? 'the BO3 look is set, and an app that draws looks is attached (the mobile app draws its scene alone)'
          : `the BO3 look is set, but nothing draws it: ${set.reason}`
  return `Drawing on: ${where}. ${got[0]?.toUpperCase()}${got.slice(1)}.`
}

async function start($: EngineInterface): Promise<void> {
  // drawn above the prompt, not as Claude Code's pinned status line, which
  // shows the plugin's id before it
  const text = noticeText(await readVersion($), await pluginVersion($))
  await update($, notice, () => text)
  // a reload during a build: follow it on
  const b = await read($, followed)
  if (b && !b.isDone && !b.isLost) follow($)
  if (await read($, watching)) {
    // a reload keeps the session's place in the list; missing from it, the
    // session goes first, told once every session after it has ended
    await editWatchers($, (entries, id) => (entries.includes(id) ? entries : [id, ...entries]))
    void watch($)
  }
  await checkTwice($)
}

export const register: Register = (on, options) => {
  const isLookOn = options.bo3_look === true
  const tips = tipsFor(isLookOn)

  // The look in the terminal, which draws no theme: its own sites, redrawn.
  lookTerminal(on, isLookOn)
  // A summary line under each run of t7kb calls in the transcript.
  cards(on)
  // The T7 Companion panel, and the line under the prompt with its tips.
  panel(on, isLookOn)

  // While the look is off and unanswered, the terminal's question as the
  // session opens (offerLook, at session.start); in the desktop and mobile
  // apps, the agent told to ask with the first message, and its question's
  // answer kept as it returns. Asked once a session, either way (lookAsked).
  // A -p run draws on no surface: nothing is said.
  on('classic.UserPromptSubmit', async ($, e, next) => {
    const submitted = await next(e)
    if (isLookOn) return submitted
    try {
      const surfaces = await $.session.surfaces()
      const isApp = !surfaces.includes('terminal') && surfaces.some(s => s === 'desktop' || s === 'mobile')
      if (!isApp || (await $.store.get(LOOK_ANSWER)) !== undefined || (await read($, lookAsked))) return submitted
      await update($, lookAsked, () => true)
    } catch (err) {
      $.ui.log(`BO3 look not offered: ${String(err)}`, { to: 'debug' })
      return submitted
    }
    return { ...submitted, additionalContext: [...(submitted.additionalContext ?? []), LOOK_NOTE] }
  })
  on('tool.call', { tool: 'AskUserQuestion' }, async ($, e, next) => {
    const done = await next(e)
    if (done.deny !== undefined || done.isError === true) return done
    const { questions } = e as unknown as { questions?: unknown }
    const { answers } = ((done as { result?: unknown }).result ?? {}) as { answers?: unknown }
    const answer = lookAnswerOf(questions, answers)
    if (answer !== undefined) {
      await keepLookAnswer($, answer).catch(err => $.ui.log(`BO3 look answer not kept: ${String(err)}`, { to: 'debug' }))
    }
    return done
  })

  on('session.start', async ($, e, next) => {
    const started = await next(e)
    void start($)
    void applyLook($, isLookOn)
    if (e.isInteractive && !isLookOn) void offerLook($)
    // each session starts on its own tip, and moves to the next every TIP_MS
    void $.clock.now().then(now => update($, tipAt, () => Math.floor(now / 1000)))
    live.tipper?.cancel()
    live.tipper = $.clock.every(TIP_MS, () => void update($, tipAt, n => n + 1))
    void $.command
      .register({ name: 'look', description: "Set t7kb's BO3 look again, and say which apps the session draws on" })
      .catch(() => undefined)
    void $.command
      .register({ name: 'panel', description: 'Open the T7 Companion panel: the build, the watch and the last searches' })
      .catch(() => undefined)
    return started
  })

  // A session that ends leaves the list, so the one before it is told again.
  // A /clear or a /resume goes on in this process: it keeps its place.
  on('session.end', async ($, e, next) => {
    if (e.reason !== 'clear' && e.reason !== 'resume') {
      await editWatchers($, (entries, id) => entries.filter(entry => ![id, e.sessionId].includes(sessionOf(entry))))
    }
    return next(e)
  })

  // Sets the look again, for an app that joined and shows none, and says why
  // one doesn't draw it.
  on('command.run', { command: 'look' }, async $ => {
    const set = await applyLook($, isLookOn)
    return { text: lookReport(await $.session.surfaces(), set) }
  })

  // The look's scene, behind the conversation in the desktop and mobile apps.
  on('ui.render', { component: 'Backdrop' }, ($, e, next) => {
    if (e.props.plugin !== 't7kb' || e.props.scene !== SCENE_NAME) return next(e)
    if (e.surface !== 'desktop' && e.surface !== 'mobile') return next(e)
    const { Svg } = $.ui.resolve(e)
    return <Svg source={SCENE} alt="A dark tactical grid with embers rising along its edges" />
  })

  on('tool.call', { tool: BUILD_TOOL }, async ($, e, next) => {
    const args = e as unknown as BuildArgs
    const sinceMs = await $.clock.now()
    const target = args.name
    // status reads a build; any other call starts one, wait too, whose call
    // returns only once it ended: follow it from the start
    if (typeof target !== 'string' || args.status === true || args.cancel === true) return next(e)
    const previous = await read($, followed)
    const b: T7kbBuild = {
      target,
      isMod: args.mod === true,
      toolsPath: typeof args.tools_path === 'string' ? args.tools_path : null,
      sinceMs,
      isStarted: false,
      polledMs: sinceMs,
      stages: [],
      isDone: false,
      isLost: false,
      isCancelled: false,
      isOk: false,
      totalSeconds: 0,
    }
    await update($, followed, () => b)
    follow($)
    const ran = await next(e)
    const answer = ran as { deny?: string; isError?: boolean }
    if (answer.deny !== undefined || answer.isError === true) {
      // refused, or it failed before starting (t7kb runs one build of a map at
      // a time): this call started nothing, and the build followed before it
      // is followed on
      stop()
      await update($, followed, () => previous)
      if (previous && !previous.isDone && !previous.isLost) follow($)
    } else if (args.wait === true) {
      // its answer is the build's report: the watch's line on its end would
      // only repeat it
      live.reported.add(target.toLowerCase())
    }
    return ran
  }).catch(($, e, next) => next(e))

  // The session hears `t7kb watch` once it works on the game, a build or
  // Radiant: through a tool, t7kb's command, or a skill read before asking the
  // person to. The map Radiant has open is claimed once the tool says it.
  on('tool.call', { tool: GAME_TOOL }, async ($, e, next) => {
    const keys = toolClaims(e.tool, e as unknown as Record<string, unknown>)
    const done = await working($, keys, () => next(e))
    if (done.deny !== undefined || done.isError === true) return done
    const map = answeredMap(textOf(done.result))
    if (map !== null && !keys.includes(map)) await claimWatch($, [map])
    return done
  }).catch(($, e, next) => next(e))
  on('tool.call', { tool: SHELL_TOOL }, async ($, e, next) => {
    const command = (e as unknown as { command?: unknown }).command
    if (typeof command !== 'string' || !isGameCommand(command)) return next(e)
    return working($, commandClaims(command), () => next(e))
  }).catch(($, e, next) => next(e))
  // A map edited as text: not refused, the way through Radiant recommended,
  // once per map and session
  on('tool.call', { tool: TEXT_EDIT_TOOL }, async ($, e, next) => {
    const done = await next(e)
    const path = (e as unknown as { file_path?: unknown }).file_path
    // a script edited is work on its map, which the person may then build and
    // run with no call to tell
    const owner = typeof path === 'string' ? ownerOfFile(path) : null
    if (owner !== null && (await read($, watching))) await claimWatch($, [owner])
    const advice = typeof path === 'string' ? (mapEditAdvice(path) ?? gdtEditAdvice(path)) : null
    if (advice === null || done.deny !== undefined || done.isError === true) return done
    const key = samePathKey(path as string)
    if (live.advised.has(key)) return done
    live.advised.add(key)
    return { ...done, context: [...(done.context ?? []), advice] }
  })

  // Every t7kb call, for the band above the prompt: a line while it runs,
  // its mark turning, then what it found. A search is also kept for the
  // panel, what was asked and the first title found.
  on('tool.call', { tool: T7KB_TOOL }, async ($, e, next) => {
    const id = e.tool_use_id
    await update($, activity, lines => [...lines.filter(line => line.id !== id), runningLine(id, e.tool, e)].slice(-ACTIVITY_KEPT))
    live.kbRunning++
    live.spinner ??= $.clock.every(SPIN_MS, () => void update($, spin, n => n + 1))
    let done
    try {
      done = await next(e)
    } finally {
      live.kbRunning--
      if (live.kbRunning === 0) {
        live.spinner?.cancel()
        live.spinner = undefined
      }
    }
    const isError = done.deny !== undefined || done.isError === true
    const text = typeof done.text === 'string' ? done.text : textOf(done.result)
    const line = doneLine(id, e.tool, e, isError, text)
    await update($, activity, lines => lines.map(one => (one.id === id ? line : one)))
    const turn = await read($, turnNo)
    await update($, history, past => [...past.filter(entry => entry.line.id !== id), { turn, line }].slice(-HISTORY_KEPT))
    const query = (e as unknown as { query?: unknown }).query
    if (e.tool.endsWith('__search') && typeof query === 'string' && !isError) {
      const top = text === null ? null : (parseHits(text)?.[0]?.title ?? null)
      await update($, lookups, list => [...list, { query, top }].slice(-12))
    }
    return done
  }).catch(($, e, next) => next(e))

  on('skill.prompt', async ($, e, next) => {
    if (isGameSkill(e.skill, e.pluginName)) await wantWatch($)
    return next(e)
  })

  on('turn.start', async ($, e, next) => {
    if (e.agentId === undefined) {
      live.turn = e.turnId
      void checkTwice($)
      void update($, activity, () => [])
      void update($, turnNo, n => n + 1)
    }
    return next(e)
  })
  // each request of the turn carries the rows added before it
  on('turn.step', async function* ($, e, next) {
    if (e.turnId === live.turn) live.unread = []
    return yield* next(e)
  })
  on('turn.complete', async ($, e, next) => {
    const done = await next(e)
    if (e.agentId === undefined) {
      live.turn = undefined
      // Claude has answered: the band lets the turn's calls go
      void update($, activity, () => [])
      // added after the turn's last request: Claude Code holds them for the
      // next one, so a prompt starts it, without repeating them
      if (live.unread.splice(0).length > 0) {
        void $.prompt.submit({ text: WAKE }).catch(() => undefined)
      }
      void tell($)
    }
    return done
  })

  // The end of the dim hint line under the prompt; the terminal alone draws it.
  on('ui.render', { component: 'PromptHint' }, async ($, e, next) => {
    const b = await read($, followed)
    if (!b) return next(e)
    await read($, tick)
    const text = buildText(b, await $.clock.now())
    const tail = e.props.tail ? `${e.props.tail} · ${text}` : text
    return next({ ...e, props: { ...e.props, tail } })
  })

  // Above the prompt, on every surface: the warning, the turn's t7kb calls,
  // then the running build.
  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    const warnings = [await read($, notice), (await read($, twice)) ? TWICE : null].filter(
      (text): text is string => text !== null,
    )
    const b = await read($, followed)
    const isBuilding = b !== null && !b.isDone && !b.isLost
    const calls = await read($, activity)
    // the apps have no line under the prompt: their tip comes here
    const isApp = e.surface !== 'terminal'
    if (e.props.hasSurvey || (warnings.length === 0 && !isBuilding && calls.length === 0 && !isApp)) return next(e)
    await read($, tick)
    const now = await $.clock.now()
    const { Box, Text } = $.ui.resolve(e)
    const rows = []
    for (const warning of warnings) rows.push(<Text color="warning">{`⚠ ${BRAND}: ${warning}`}</Text>)
    const tipRow = isApp ? (
      <Text dimColor wrap="truncate-end">
        <Text color={ORANGE}>◢ T7 Companion</Text>
        {`  tip: ${tips[(await read($, tipAt)) % tips.length]}`}
      </Text>
    ) : null
    if (calls.length > 0) {
      const turning = SPIN[(await read($, spin)) % SPIN.length] ?? SPIN[0]
      const shown = calls.slice(-ACTIVITY_SHOWN)
      rows.push(
        <Box flexDirection="column" borderStyle="single" borderColor={TERMINAL_ORANGE} paddingX={1}>
          <Text color={TERMINAL_ORANGE} bold>
            {`t7kb · this turn${calls.length > shown.length ? ` · ${calls.length - shown.length} earlier` : ''}`}
          </Text>
          {shown.map(call => (
            <Box>
              <Box flexGrow={1} flexShrink={1}>
                <Text wrap="truncate-end">{`${call.isRunning ? turning : call.mark} ${call.text}`}</Text>
              </Box>
              {call.right !== '' && (
                <Box flexShrink={0} marginLeft={2}>
                  <Text dimColor>{call.right}</Text>
                </Box>
              )}
            </Box>
          ))}
        </Box>,
      )
    }
    if (isBuilding) {
      const phase = await read($, tick)
      const running = b.stages.find(s => s.state === 'running')
      const total = b.stages.length
      const done = b.stages.filter(s => s.state === 'done').length
      const label = running
        ? `${b.target} · ${runningText(running, b, now)}`
        : `${b.target} · starting`
      const suffix = total > 0 ? ` stage ${Math.min(done + 1, total)} of ${total}` : ''
      if (e.surface !== 'terminal') {
        // Text in a proportional font wraps where the terminal's cells don't:
        // Claude Code's own progress bar, drawn each surface's way
        const { Progress } = $.ui.resolve(e)
        rows.push(
          total === 0 ? (
            <Progress label={label} color={isLookOn ? ORANGE : 'claude'} />
          ) : (
            <Progress
              label={label}
              value={done}
              max={total}
              valueText={suffix.trim()}
              color={isLookOn ? ORANGE : 'claude'}
            />
          ),
        )
        if (tipRow !== null) rows.push(tipRow)
        return rows.length === 1 && rows[0] !== undefined ? rows[0] : <Box flexDirection="column">{rows}</Box>
      }
      // The terminal: a bar of our own, whose comet moves while a stage runs,
      // where Progress stands still.
      const width = Math.max(MIN_BAR_CELLS, e.props.bodyColumns - label.length - '  '.length - suffix.length)
      const cells = barCells(b, width)
      const comet = cometAt(cells.running, phase)
      // the BO3 look: the menus' orange, done and running alike, told apart by
      // their shade as ever
      const doneColor = isLookOn ? TERMINAL_ORANGE : 'success'
      const runColor = isLookOn ? TERMINAL_ORANGE : 'claude'
      rows.push(
        <Box>
          <Text bold>{label}</Text>
          <Text>{'  '}</Text>
          {/* cells of one height, told apart by their shade, so the bar reads
              without its colors: done is solid, the running stage medium with a
              denser comet sweeping it, what is to come light */}
          <Text color={doneColor}>{'█'.repeat(cells.done)}</Text>
          <Text color={runColor}>{'▒'.repeat(comet.before)}</Text>
          <Text color={runColor}>{comet.comet}</Text>
          <Text color={runColor}>{'▒'.repeat(comet.after)}</Text>
          <Text dimColor>{'░'.repeat(cells.planned)}</Text>
          {suffix !== '' && <Text dimColor>{suffix}</Text>}
        </Box>,
      )
    }
    if (tipRow !== null) rows.push(tipRow)
    // one row stands alone: a column around it may draw a blank row under it
    const [only, ...more] = rows
    return only !== undefined && more.length === 0 ? only : <Box flexDirection="column">{rows}</Box>
  })
}
