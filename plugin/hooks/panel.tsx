import { atom, read, update } from 'claude-code'
import type { On } from 'claude-code'

import type { ActivityLine } from './activity'
import { SPIN } from './activity'
import { buildText, clock, finishedText, liveSeconds } from './build'
import { TERMINAL_ORANGE } from './look'

// The T7 Companion panel beside the conversation: this turn's t7kb calls and
// the session's before them, each unfolding on a press into what it found; the
// build; the watch. And the line under the prompt, with a tip that changes
// every half minute.

export const PANEL = 't7kb-panel'

// The values the panel reads, as register.tsx keeps them (the same keys and
// shape tags as there).
const followed = atom({ plugin: 't7kb', key: 'build' } as const, null, { shape: 'build-2' })
const watching = atom({ plugin: 't7kb', key: 'watch' } as const, false)
const tick = atom({ plugin: 't7kb', key: 'tick' } as const, 0)
const heardLog = atom({ plugin: 't7kb', key: 'heard' } as const, [])
const activity = atom({ plugin: 't7kb', key: 'activity' } as const, [])
const history = atom({ plugin: 't7kb', key: 'history' } as const, [])
const spin = atom({ plugin: 't7kb', key: 'spin' } as const, 0)
const tipAt = atom({ plugin: 't7kb', key: 'tip' } as const, 0)
// The sections and calls the person folded or unfolded: each flips its default.
const toggled = atom({ plugin: 't7kb', key: 'toggled' } as const, [])

const STAGE_MARK = { done: '✓', failed: '✗', running: '●', planned: '○' } as const

// The BO3 look is off until the person turns it on: these tips, spread among
// the others, say where. With the look on, one tip says how to turn it off.
const TURN_ON = {
  config: "/config, search t7kb: turn on the BO3 look, Black Ops III's colors for Claude Code",
  desktop: 'In the desktop app, the BO3 look sets a dark grid and embers behind the conversation: /config, search t7kb',
  terminal: "In the terminal, the BO3 look puts orange marks on the chat and the game's words on Claude's work: /config, search t7kb",
} as const
const TURN_OFF = "/config, search t7kb: turn the BO3 look off for Claude Code's own colors"

/** What a user can do with the plugin, one under the prompt at a time. */
const TIPS = [
  // the plugin
  '/t7kb:panel lists every t7kb call of this session, and what each one found',
  TURN_ON.config,
  'ctrl+o shows the full raw answer behind each short t7kb line in the chat',
  '/theme: pick a Black Ops III theme (dark or light) to give Claude Code an orange accent',
  'Short on RAM? /config, search t7kb: turn the search vectors off: 650 MB less, ~2 s per search',
  TURN_ON.desktop,
  '/t7kb:setup-or-update updates the t7kb tool and its knowledge base',
  'Once Claude has built or launched your map, it sees new script errors and build results by itself',
  "/plugin configure t7kb@t7-reapy: the plugin's options, the BO3 look and the search vectors among them",
  'Ask Claude for a build in the background: the bar above the prompt shows each stage',
  TURN_ON.terminal,
  // the tools
  "Map crashed? Ask Claude to read the game's console log",
  'Before you link, ask Claude to check your GDTs: broken references and missing files show up early',
  'Claude edits a GDT with a dry run first: nothing is written until you agree',
  'Renaming or removing an asset? Ask Claude what points to it first',
  'Edited a stock asset but the game keeps the original? Ask Claude to check the zone',
  'Fast file too big? Ask Claude why an asset is in the build, and how much it weighs',
  "Claude edits your map live in the open Radiant, so saving in Radiant won't overwrite its changes",
  'Claude can open a map in Radiant, list its entities and see its 3D and 2D views',
  'Want a custom shader? Claude can decompile a stock one to HLSL to start from',
  'Claude reads whole documents from the knowledge base, not just the search snippets',
  'Every t7kb tool also runs in a shell: t7kb --help',
  'In t7kb search results, ▰▰▰▱▱ is how far a source is trusted: stock > guides > forums > Discord',
  // the skills
  'No need to name a skill: ask about GSC, Radiant, AI or FX and the right one loads',
  'Script error? The t7kb:debugging skill finds the console log and reads the call stack',
  'Zombies standing still, or a dog round that never ends? The t7kb:zombies-ai skill covers it',
  'Flat or washed-out lighting? The t7kb:lighting skill covers SSI, exposure and reflection probes',
  'Buses, trains, elevators: t7kb:moving-platforms keeps riders and zombies on board',
  'Ripping a gun, a prop or a map from another CoD? t7kb:porting-from-cods picks the extractor and gets it into BO3',
  'HUD, menus, perk icons: t7kb:hud-lui covers LUI and its Lua',
  'Build failed? t7kb:compiling says which stage to rerun, and which warnings are harmless',
  // contributing
  'A skill got something wrong? t7kb:contribute sends the fix to the project',
  'Lost an hour to a trap no skill mentions? Ask Claude to add it to the right skill',
  'Ideas and bugs: github.com/McReaper/t7_companion/issues',
] as const

/** The tips to show: with the look on, how to turn it off rather than on. */
export function tipsFor(isLookOn: boolean): readonly string[] {
  if (!isLookOn) return TIPS
  const turnOn: readonly string[] = Object.values(TURN_ON)
  return [...TIPS.filter(tip => !turnOn.includes(tip)), TURN_OFF]
}

/** Every section opens at first; a call's detail opens on a press. */
const OPEN_FIRST = new Set(['turn', 'session', 'build', 'watch'])

export function panel(on: On, isLookOn: boolean): void {
  const accent = isLookOn ? TERMINAL_ORANGE : 'claude'
  const tips = tipsFor(isLookOn)

  on('command.run', { command: 'panel' }, async $ => {
    await $.ui.open({ id: PANEL, title: 'T7 Companion' })
    return { text: 'T7 Companion panel opened.' }
  })

  on('ui.render', { component: 'Pane', requestId: PANEL }, async ($, e) => {
    const { Box, Text, Button } = $.ui.resolve(e)
    const flipped = new Set(await read($, toggled))
    const isOpen = (key: string) => OPEN_FIRST.has(key) !== flipped.has(key)
    const flip = (key: string) => () =>
      update($, toggled, keys => (keys.includes(key) ? keys.filter(k => k !== key) : [...keys, key]))
    const turning = SPIN[(await read($, spin)) % SPIN.length] ?? SPIN[0]

    const header = (key: string, title: string, count: string) => (
      <Button plain key={`section:${key}`} onPress={flip(key)}>
        <Text color={accent} bold>{`${isOpen(key) ? '▾' : '▸'} ${title}`}</Text>
        <Text dimColor>{count === '' ? '' : `  ${count}`}</Text>
      </Button>
    )
    // A row in two parts, laid out by the surface rather than counted in
    // characters: its text grows and is cut at its end, what it found keeps to
    // the right edge. A proportional font (the desktop app's) lines up too.
    const row = (left: ReturnType<typeof Text>, right: string, indent = 0) => (
      <Box paddingLeft={indent}>
        <Box flexGrow={1} flexShrink={1}>
          {left}
        </Box>
        {right !== '' && (
          <Box flexShrink={0} marginLeft={2}>
            <Text dimColor wrap="truncate-end">
              {right}
            </Text>
          </Box>
        )}
      </Box>
    )
    // a call: its line, pressed to unfold what it found
    const call = (line: ActivityLine) => {
      const key = `call:${line.id}`
      const open = isOpen(key)
      const hasMore = (line.detail?.length ?? 0) > 0
      return (
        <Box flexDirection="column">
          {row(
            <Button plain key={key} onPress={flip(key)}>
              <Text wrap="truncate-end">{`${hasMore ? (open ? '▾' : '▸') : ' '} ${line.isRunning ? turning : line.mark} ${line.text}`}</Text>
            </Button>,
            line.right,
          )}
          {open &&
            (line.detail ?? []).map(found =>
              row(
                <Text dimColor={found.mark === '·'} wrap="truncate-end">{`${found.mark} ${found.text}`}</Text>,
                found.right ?? '',
                5,
              ),
            )}
        </Box>
      )
    }

    const now = await $.clock.now()
    await read($, tick)
    const b = await read($, followed)
    const turn = await read($, activity)
    const past = await read($, history)
    const heard = await read($, heardLog)
    const done = turn.filter(line => !line.isRunning).length
    const before = past.filter(entry => !turn.some(line => line.id === entry.line.id))

    // the session's earlier calls, a dim rule before each turn's
    const session = []
    let lastTurn = -1
    for (const entry of before.slice(-30)) {
      if (entry.turn !== lastTurn) {
        session.push(<Text dimColor>{`  ─ turn ${entry.turn}`}</Text>)
        lastTurn = entry.turn
      }
      session.push(call(entry.line))
    }

    return (
      <Box flexDirection="column" gap={1}>
        <Box flexDirection="column">
          {header('turn', 'This turn', turn.length === 0 ? '' : `${done}/${turn.length} calls`)}
          {isOpen('turn') &&
            (turn.length === 0 ? <Text dimColor>  No t7kb call yet this turn.</Text> : turn.map(call))}
        </Box>
        <Box flexDirection="column">
          {header('session', 'Earlier this session', before.length === 0 ? '' : `${before.length} calls`)}
          {isOpen('session') && (before.length === 0 ? <Text dimColor>  Nothing before this turn.</Text> : session)}
        </Box>
        <Box flexDirection="column">
          {header('build', 'Build', b === null ? '' : b.isDone || b.isLost ? finishedText(b) : buildText(b, now))}
          {isOpen('build') &&
            (b === null ? (
              <Text dimColor>  No build yet.</Text>
            ) : (
              b.stages.map(s =>
                row(
                  <Text dimColor={s.state === 'planned'}>{`${STAGE_MARK[s.state]} ${s.name}`}</Text>,
                  `${s.state === 'planned' ? '' : clock(liveSeconds(s, b, now))}${s.errors > 0 ? `  ${s.errors} errors` : ''}`,
                  2,
                ),
              )
            ))}
        </Box>
        <Box flexDirection="column">
          {header('watch', 'Watch', `${(await read($, watching)) ? 'on' : 'off'} · ${heard.length} lines`)}
          {isOpen('watch') &&
            (heard.length === 0 ? (
              <Text dimColor>  Nothing heard. The watch starts with the first build, game log or Radiant call.</Text>
            ) : (
              heard.slice(-12).map(line => <Text wrap="truncate-end">{`  ${line}`}</Text>)
            ))}
        </Box>
      </Box>
    )
  })

  // The line under the prompt: the plugin's name and a tip, the next one every
  // half minute. The build and the watch have their own rows: the hint line's
  // end and the band. A status line of the person's own stays above it.
  on('ui.render', { component: 'StatusLine' }, async ($, e, next) => {
    if (e.surface !== 'terminal' || e.props.maxRows === 0) return next(e)
    const { Box, Text } = $.ui.resolve(e)
    const row = (
      <Text wrap="truncate-end">
        <Text color={accent}>◢ T7 Companion</Text>
        <Text dimColor>{`  tip: ${tips[(await read($, tipAt)) % tips.length]}`}</Text>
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
