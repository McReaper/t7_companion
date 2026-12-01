import { atom, read, update } from 'claude-code'
import type { EngineInterface, On, Timer } from 'claude-code'

import { buildText, finishedText } from './build'
import { TERMINAL_ORANGE } from './look'

// The BO3 look in the terminal, which draws no theme: the window's underlay,
// the welcome, the working line and the line that closes a turn, the rows of
// the transcript, the code blocks and the status line. Each state reads by its
// shape or brightness, never by its color alone.

/** T7 Companion's logo in characters: its three panels' outlines. */
export const LOGO_OUTLINE = [
  '┌────┐ ┌───┐ ┌────┐',
  '└┐   │ │   │ │   ┌┘',
  ' │   │ │   │ │   │ ',
  ' │   │ │   │ │   │ ',
  '┌┘   │ │   │ │   └┐',
  '└────┘ └───┘ └────┘',
] as const
/** The circuit inside the panels, on the same grid. */
export const LOGO_CIRCUIT = [
  '                   ',
  '  ○─╮    ╷    ╭─○  ',
  '    │    ○    │    ',
  '  ○─╯    │    ╰─○  ',
  '    ○    ○    ○    ',
  '                   ',
] as const

/** Which panel a column of the logo is in: 0, 1 or 2. */
function panelOf(col: number): number {
  return col <= 5 ? 0 : col <= 11 ? 1 : 2
}

// Where each line character of the outline joins its neighbours.
const JOINS: Record<string, readonly (readonly [number, number])[]> = {
  '┌': [[0, 1], [1, 0]],
  '┐': [[0, -1], [1, 0]],
  '└': [[-1, 0], [0, 1]],
  '┘': [[-1, 0], [0, -1]],
  '─': [[0, -1], [0, 1]],
  '│': [[-1, 0], [1, 0]],
}

/**
 * Each panel's outline cells in the order a light runs round them: from its
 * top left corner, one joined cell to the next, back to the corner.
 */
export function outlineLaps(): [number, number][][] {
  const charAt = (row: number, col: number) => LOGO_OUTLINE[row]?.[col] ?? ' '
  return [0, 1, 2].map(panel => {
    const top = LOGO_OUTLINE[0]
    const first = [...top].findIndex((ch, col) => ch === '┌' && panelOf(col) === panel)
    const lap: [number, number][] = []
    let [row, col] = [0, first]
    let [fromRow, fromCol] = [0, first - 1]
    do {
      lap.push([row, col])
      const exit = (JOINS[charAt(row, col)] ?? []).find(([dr, dc]) => row + dr !== fromRow || col + dc !== fromCol)
      if (exit === undefined) break
      ;[fromRow, fromCol] = [row, col]
      ;[row, col] = [row + exit[0], col + exit[1]]
    } while ((row !== 0 || col !== first) && lap.length < 200)
    return lap
  })
}

const LAPS = outlineLaps()

/** How bright a logo cell is at `phase`: 2 a light's head, 1 its tail, 0 none. */
export function glowAt(row: number, col: number, phase: number): 0 | 1 | 2 {
  const lap = LAPS[panelOf(col)] ?? []
  const at = lap.findIndex(([r, c]) => r === row && c === col)
  if (at < 0) return 0
  // each panel's light runs at its own pace, from its own place
  const panel = panelOf(col)
  const head = Math.floor(phase / (panel + 1)) % lap.length
  const behind = (head - at + lap.length) % lap.length
  return behind === 0 ? 2 : behind <= 2 ? 1 : 0
}

/** A light's head draws its cell in heavy lines: it reads by its shape too. */
const HEAVY: Record<string, string> = { '┌': '┏', '┐': '┓', '└': '┗', '┘': '┛', '─': '━', '│': '┃' }

// The welcome's frame holds the window's first rows: the logo sits below it,
// halfway down the right edge.
const BELOW_WELCOME = 10

/** The working line's words while a turn runs, for Claude Code's own. */
export const WORKING = [
  'Compiling',
  'Linking',
  'Baking lights',
  'Converting GDTs',
  'Packing the zone',
  'Spawning zombies',
  'Rebuilding barriers',
  'Pack-a-Punching',
  'Rolling the box',
  'Charging the Wunderwaffe',
  'Reading the console log',
  'Placing probes',
] as const
/** The past-tense word of the line that closes a turn. */
export const DONE = ['Survived', 'Compiled', 'Linked', 'Baked', 'Packed', 'Pack-a-Punched', 'Rebuilt'] as const

/** One of `words`, the same for the same engine word: a turn keeps its own. */
export function pick<T extends string>(words: readonly T[], seed: string): T {
  let h = 0
  for (const ch of seed) h = (h * 31 + ch.charCodeAt(0)) >>> 0
  return words[h % words.length] as T
}

/** The embers rising at the window's edges: column from the edge, pace, start. */
const EMBERS: readonly (readonly [number, number, number])[] = [
  [2, 3, 0],
  [5, 4, 7],
  [3, 5, 13],
  [-3, 3, 4],
  [-6, 5, 10],
  [-2, 4, 16],
]

// The build followed and the watch, as register.tsx keeps them: the same
// values, read here for the status line (the same shape tag as there).
const followed = atom({ plugin: 't7kb', key: 'build' } as const, null, { shape: 'build-2' })
const watching = atom({ plugin: 't7kb', key: 'watch' } as const, false)

// The phase the underlay's lights and embers move by, a step each STEP_MS,
// counted while a terminal in its fullscreen layout draws the underlay.
const glow = atom({ plugin: 't7kb', key: 'glow' } as const, 0)
const STEP_MS = 400
const live: { timer: Timer | undefined } = { timer: undefined }

function startGlow($: EngineInterface): void {
  if (live.timer !== undefined) return
  live.timer = $.clock.every(STEP_MS, () => void update($, glow, n => n + 1))
}

/** What the status line adds: the plugin, and what it follows. */
export type StatusFacts = { isWatching: boolean; build: string | null }

export function statusText(facts: StatusFacts): string {
  const parts = ['◢ T7 Companion']
  if (facts.isWatching) parts.push('watching the game')
  if (facts.build !== null) parts.push(facts.build)
  return parts.join(' · ')
}

async function statusFacts($: EngineInterface): Promise<StatusFacts> {
  const b = await read($, followed)
  const now = await $.clock.now()
  const build = b === null ? null : b.isDone || b.isLost ? finishedText(b) : buildText(b, now)
  return { isWatching: await read($, watching), build }
}

/** Hooks the terminal's sites when the look is on. */
export function lookTerminal(on: On, isLookOn: boolean): void {
  if (!isLookOn) return

  // The window's underlay, fullscreen only: a grid of dots, the logo halfway
  // down the right edge with a light running round each panel, embers at the
  // edges.
  on('ui.render', { component: 'Underlay' }, async ($, e, next) => {
    if (e.plugin !== 't7kb') return next(e)
    startGlow($)
    const phase = await read($, glow)
    const { Box, Text } = $.ui.resolve(e)
    const { columns, rows } = e.props
    const grid = []
    for (let row = 2; row < rows; row += 4) {
      const line = Array.from({ length: Math.ceil(columns / 10) }, () => '·'.padEnd(10)).join('').slice(0, columns)
      grid.push(
        <Box position="absolute" top={row} left={0}>
          <Text color="subtle">{line}</Text>
        </Box>,
      )
    }
    const logo = LOGO_OUTLINE.map((line, row) => (
      <Box>
        {[...line].map((ch, col) => {
          const lit = glowAt(row, col, phase)
          const inner = LOGO_CIRCUIT[row]?.[col] ?? ' '
          if (ch === ' ') return <Text color={TERMINAL_ORANGE} dimColor>{inner}</Text>
          return (
            <Text color={TERMINAL_ORANGE} bold={lit === 2} dimColor={lit === 0}>
              {lit === 2 ? (HEAVY[ch] ?? ch) : ch}
            </Text>
          )
        })}
      </Box>
    ))
    const embers = EMBERS.map(([edge, pace, start]) => {
      const height = Math.max(rows - 2, 1)
      const climbed = Math.floor((phase + start * pace) / pace) % height
      const col = edge >= 0 ? edge : columns + edge
      // bright and round low down, a dim dot as it rises
      return (
        <Box position="absolute" top={rows - 1 - climbed} left={col}>
          <Text color={TERMINAL_ORANGE} dimColor={climbed > height / 2}>
            {climbed > height / 3 ? '·' : '•'}
          </Text>
        </Box>
      )
    })
    return (
      <Box width={columns} height={rows}>
        {grid}
        <Box position="absolute" top={Math.max(BELOW_WELCOME, Math.floor(rows / 2) - 3)} right={3} flexDirection="column">
          {logo}
        </Box>
        {embers}
      </Box>
    )
  })

  // The welcome: the logo and the session's facts, in an orange frame.
  on('ui.render', { component: 'Welcome' }, ($, e, next) => {
    if (e.surface !== 'terminal') return next(e)
    const { Box, Text } = $.ui.resolve(e)
    const { version, model, plan, cwd } = e.props
    return (
      <Box borderStyle="single" borderColor={TERMINAL_ORANGE} paddingX={1} gap={3}>
        <Box flexDirection="column">
          {LOGO_OUTLINE.map((line, row) => (
            <Box>
              {[...line].map((ch, col) =>
                ch === ' ' ? (
                  <Text color={TERMINAL_ORANGE} dimColor>
                    {LOGO_CIRCUIT[row]?.[col] ?? ' '}
                  </Text>
                ) : (
                  <Text color={TERMINAL_ORANGE}>{ch}</Text>
                ),
              )}
            </Box>
          ))}
        </Box>
        <Box flexDirection="column">
          <Text color={TERMINAL_ORANGE} bold>
            T7 Companion
          </Text>
          <Text>Black Ops III modding</Text>
          <Text> </Text>
          <Text dimColor>{`Claude Code v${version}`}</Text>
          <Text dimColor>{[model, plan].filter(s => s !== '').join(' · ')}</Text>
          {cwd !== '' && <Text dimColor>{cwd}</Text>}
        </Box>
      </Box>
    )
  })

  // The working line and the line that closes a turn, in BO3's words.
  on('ui.render', { component: 'Spinner' }, ($, e, next) => {
    if (e.surface !== 'terminal' || e.props.message !== null) return next(e)
    return next({ ...e, props: { ...e.props, word: pick(WORKING, e.props.word) } })
  })
  on('ui.render', { component: 'TurnDuration' }, ($, e, next) => {
    if (e.surface !== 'terminal') return next(e)
    return next({ ...e, props: { ...e.props, word: pick(DONE, e.props.word) } })
  })

  // The person's prompt: a solid orange bar down its left, as a selected menu
  // row. A Box with a background fills every row of the message.
  on('ui.render', { component: 'UserMessage' }, async ($, e, next) => {
    if (e.surface !== 'terminal' || !['composer', 'bridge'].includes(e.props.origin.kind)) return next(e)
    const row = await next(e)
    const { Box } = $.ui.resolve(e)
    return (
      <Box>
        <Box width={1} backgroundColor={TERMINAL_ORANGE} marginRight={1} />
        <Box flexGrow={1}>{row}</Box>
      </Box>
    )
  })

  // A reply: the HUD's two brackets, at its top left and its bottom right.
  on('ui.render', { component: 'AssistantMessage' }, async ($, e, next) => {
    if (e.surface !== 'terminal') return next(e)
    const block = await next(e)
    const { Box, Text } = $.ui.resolve(e)
    return (
      <Box>
        <Box width={1} flexDirection="column">
          <Text color={TERMINAL_ORANGE}>┌</Text>
        </Box>
        <Box flexGrow={1}>{block}</Box>
        <Box width={1} flexDirection="column" justifyContent="flex-end">
          <Text color={TERMINAL_ORANGE}>┘</Text>
        </Box>
      </Box>
    )
  })

  // A code block: a rule above with its language, and one below; nothing at
  // its sides, so its lines copy as they are.
  on('ui.render', { component: 'CodeBlock' }, async ($, e, next) => {
    if (e.surface !== 'terminal' || !e.props.isClosed) return next(e)
    const block = await next(e)
    const { Box, Text } = $.ui.resolve(e)
    const label = e.props.language === '' ? '' : ` ${e.props.language} `
    return (
      <Box flexDirection="column">
        <Text color={TERMINAL_ORANGE} dimColor>{`╱─${label}${'─'.repeat(24)}`}</Text>
        {block}
        <Text color={TERMINAL_ORANGE} dimColor>{`${'─'.repeat(26 + label.length)}╱`}</Text>
      </Box>
    )
  })

  // The status line: the person's own, if any, then the plugin's row.
  on('ui.render', { component: 'StatusLine' }, async ($, e, next) => {
    if (e.surface !== 'terminal' || e.props.maxRows === 0) return next(e)
    const { Box, Text } = $.ui.resolve(e)
    const row = (
      <Text color={TERMINAL_ORANGE} wrap="truncate-end">
        {statusText(await statusFacts($))}
      </Text>
    )
    if (e.props.text === null) return row
    if (e.props.maxRows < 2) return next(e)
    return (
      <Box flexDirection="column">
        {await next(e)}
        {row}
      </Box>
    )
  })
}
