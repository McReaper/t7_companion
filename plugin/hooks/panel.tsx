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
// Whether the panel is open: the BO3 look's scene recentres while it is.
const paneOpen = atom({ plugin: 't7kb', key: 'paneOpen' } as const, false)

const STAGE_MARK = { done: '✓', failed: '✗', running: '●', planned: '○' } as const

/** What a user can do with the plugin, one under the prompt at a time. */
export const TIPS = [
  // the plugin
  "/t7kb:panel opens this session's t7kb calls, build and watch beside the chat",
  "ctrl+o shows t7kb's answers raw in the transcript",
  '/theme → Black Ops III colors Claude Code itself, dark or light',
  '/config, search t7kb: turn the BO3 look off, or the search vectors to save ~650 MB',
  '/t7kb:look sets the BO3 look again, and says which apps draw it',
  '/t7kb:setup-or-update updates t7kb and its knowledge base',
  'the watch hears the game and your builds once a session works on them, and tells Claude',
  'ask for a build in the background: the bar above the prompt follows each stage',
  // the tools
  "game_log reads the game's console log: ask why the map crashed after a run",
  "gdt_check finds a GDT's broken references and missing files before the linker does",
  'gdt_edit makes a dry run first: nothing is saved until you say so',
  'gdt_refs lists what points at an asset, before you rename or remove it',
  'zone_check and zone_explain say why an asset is missing from the zone',
  'map_edit changes a map through the running Radiant, so its next save keeps the edit',
  'radiant_open opens a map in Radiant; map_find and map_view read what it holds',
  'shader_decompile turns a compiled shader back into HLSL to learn from',
  'search, then get: Claude reads whole documents, not just their snippets',
  'every t7kb tool has a CLI twin: run t7kb --help in a shell',
  'reliability ▰▰▰▰▰: stock files beat forums, forums beat Discord',
  // the skills
  "t7kb's skills join by themselves: ask about GSC, Radiant, AI, FX, and the right one loads",
  "t7kb:debugging knows where the console log is, and how to read a script's call stack",
  't7kb:zombies-ai: spawners, risers, dog rounds, zombies that dance and never attack',
  't7kb:lighting: SSI, exposure, reflection probes, and why a room looks flat',
  't7kb:moving-platforms: buses, elevators, riders that slide or fall through',
  "t7kb:crossref reads other CoD titles' scripts as a reference for a port",
  't7kb:hud-lui: LUI widgets, perk icons, the Lua side of clientfields',
  't7kb:compiling: which stage to rerun, and when a linker warning is only a warning',
  // contributing
  "a skill was wrong, or missed a trap? t7kb:contribute sends the fix upstream",
  'found a silent failure the skills miss? ask Claude to add it to the skill that owns it',
  'an idea or a bug: github.com/McReaper/t7_companion/issues',
] as const

/** Every section opens at first; a call's detail opens on a press. */
const OPEN_FIRST = new Set(['turn', 'session', 'build', 'watch'])

export function panel(on: On, isLookOn: boolean): void {
  const accent = isLookOn ? TERMINAL_ORANGE : 'claude'

  on('command.run', { command: 'panel' }, async $ => {
    const opened = await $.ui.open({ id: PANEL, title: 'T7 Companion' })
    await update($, paneOpen, () => opened.isPlaced)
    return { text: 'T7 Companion panel opened.' }
  })
  on('ui.close', { id: PANEL }, async ($, e, next) => {
    const closed = await next(e)
    await update($, paneOpen, () => false)
    return closed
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
        <Text dimColor>{`  tip: ${TIPS[(await read($, tipAt)) % TIPS.length]}`}</Text>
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
