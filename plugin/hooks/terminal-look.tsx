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

/** The working line's words while a turn runs, for Claude Code's own. */
export const WORKING = [
  'Turning on the power',
  'Rolling the mystery box',
  'Pack-a-Punching',
  'Chugging Juggernog',
  'Rebuilding barriers',
  'Training a horde',
  'Charging the Wunderwaffe',
  'Dodging a Panzer',
  'Feeding the Apothicon',
  'Collecting souls',
  'Riding the bus',
  'Calling the elevator',
  'Knifing a crawler',
  'Hunting a BSP leak',
  'Baking the lights',
  'Linking the zone',
  'Placing reflection probes',
  'Sealing the map',
] as const
/** The past-tense words of the line that closes a turn: `Survived for 9s`. */
export const DONE = [
  'Survived',
  'Held out',
  'Ran laps',
  'Camped',
  'Pack-a-Punched',
  'Compiled',
  'Linked',
  'Baked',
] as const

/** One of `words`, the same for the same engine word: a turn keeps its own. */
export function pick<T extends string>(words: readonly T[], seed: string): T {
  let h = 0
  for (const ch of seed) h = (h * 31 + ch.charCodeAt(0)) >>> 0
  return words[h % words.length] as T
}

/**
 * The embers rising across the window, thicker at its edges: where across it
 * (a share of its width), how many steps a row takes, where in its climb it
 * starts, and which way it drifts.
 */
const EMBERS: readonly (readonly [number, number, number, number])[] = [
  [0.01, 3, 0, 1],
  [0.03, 4, 21, -1],
  [0.05, 5, 9, 1],
  [0.08, 3, 33, -1],
  [0.11, 6, 14, 1],
  [0.15, 4, 40, -1],
  [0.2, 5, 5, 1],
  [0.27, 6, 27, -1],
  [0.35, 7, 12, 1],
  [0.44, 6, 36, -1],
  [0.52, 7, 2, 1],
  [0.6, 6, 24, -1],
  [0.68, 5, 17, 1],
  [0.75, 6, 31, -1],
  [0.81, 4, 7, 1],
  [0.86, 5, 38, -1],
  [0.9, 3, 19, 1],
  [0.93, 4, 3, -1],
  [0.96, 5, 28, 1],
  [0.98, 3, 11, -1],
]

// The build followed and the watch, as register.tsx keeps them: the same
// values, read here for the status line (the same shape tag as there).
const followed = atom({ plugin: 't7kb', key: 'build' } as const, null, { shape: 'build-2' })
const watching = atom({ plugin: 't7kb', key: 'watch' } as const, false)

// The phase the underlay's embers move by, a step each STEP_MS,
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

  // The window's underlay, fullscreen only: a grid of dots, and embers rising
  // across it, drifting as they go.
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
    const height = Math.max(rows - 1, 1)
    const embers = EMBERS.map(([across, pace, start, drift]) => {
      const climbed = (Math.floor(phase / pace) + start) % height
      // it sways a cell aside every few rows as it climbs
      const col = Math.min(columns - 1, Math.max(0, Math.round(across * (columns - 1)) + drift * (Math.floor(climbed / 4) % 2)))
      // a bright round ember low down, a dim dot high up
      const isHigh = climbed > height / 2
      return (
        <Box position="absolute" top={rows - 1 - climbed} left={col}>
          <Text color={TERMINAL_ORANGE} dimColor={isHigh}>
            {climbed < height / 4 ? '•' : '·'}
          </Text>
        </Box>
      )
    })
    return (
      <Box width={columns} height={rows}>
        {grid}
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
