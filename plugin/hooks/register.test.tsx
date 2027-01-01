import { expect, mock, test } from 'claude-code/testing'
import type { On, ThemeSetArgs } from 'claude-code'
import type { T7kbBuild } from '../types'
import type { StagePlan } from './build'

import { checkColors } from './make-colors.js'
import { DONE, WORKING } from './terminal-look'
import { buildCard, gdtCard, parseHits, parseRead } from './cards'
import { doneLine, runningLine, summaryOf } from './activity'
import { buildText, finishedText, stageTimeText, toBuild } from './build'
import { gdtEditCard, gdtFindCard, gdtGetCard, gdtRefsCard, gdtSchemaCard } from './gdt-cards'
import { tipsFor } from './panel'
import {
  answeredMap,
  commandClaims,
  hearerOf,
  isGameCommand,
  isStageStart,
  ownerOfFile,
  parseSaid,
  toolClaims,
  withClaims,
  withoutStart,
} from './watch'
import { APP_QUESTION, LOOK_CHOICES, LOOK_NOTE, TERMINAL_QUESTION } from './register'

const MOD = 't7kb'
const NOW = Date.UTC(2026, 10, 29, 14, 0, 0)

// What `t7kb build zm_mymap --status` prints, at three moments.
const PREVIOUS = {
  target: 'zm_mymap',
  started: '2026-11-28T11:00:00.5+01:00',
  planned: ['link'],
  done: true,
  report: { ok: true, stages: [{ name: 'link', ok: true, seconds: 90 }] },
}
const RUNNING = {
  target: 'zm_mymap',
  started: '2026-11-29T15:00:00.1234567+01:00',
  planned: ['compile', 'light', 'link'],
  running: 'light',
  done: false,
  report: { ok: false, stages: [{ name: 'compile', ok: true, seconds: 2 }] },
}
const FAILED = {
  ...RUNNING,
  running: undefined,
  done: true,
  report: {
    ok: false,
    failed_stage: 'link',
    stages: [
      { name: 'compile', ok: true, seconds: 2 },
      { name: 'light', ok: true, seconds: 5 },
      { name: 'link', ok: false, seconds: 3, errors: ['a', 'b', 'c'] },
    ],
  },
}

const CANCELLED = {
  ...FAILED,
  report: {
    ok: false,
    cancelled: true,
    failed_stage: 'light',
    stages: [
      { name: 'compile', ok: true, seconds: 2 },
      { name: 'light', ok: false, seconds: 5, errors: ['cancelled'] },
    ],
  },
}

const ABOVE = {
  plugin: MOD,
  component: 'AbovePrompt',
  props: {
    hasSurvey: false,
    isCollapsed: false,
    isWorking: true,
    maxRows: 3,
    bodyColumns: 100,
    scroll: { offset: 0, bodyRows: 3 },
    view: {},
  },
} as const

const HINT = {
  plugin: MOD,
  component: 'PromptHint',
  props: { isDraft: false, isWorking: false, hint: 'auto mode on' },
} as const

const ran = (stdout: string, exitCode = 0) => ({
  value: { exitCode, stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false },
})

test('a build the agent starts shows its stages, then its verdict', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local', TA_TOOLS_PATH: 'D:\\BO3' })
  let state: object = PREVIOUS
  const runs: string[][] = []
  on('process.run', (_, e) => {
    runs.push([...e.argv])
    return ran(e.argv[1] === '--version' ? 't7kb version 4.3.0\n' : JSON.stringify(state))
  })
  const notices: (string | undefined)[] = []
  on('ui.status', (_, e) => {
    notices.push(e.text)
    return { value: undefined }
  })
  const toasts: string[] = []
  on('ui.toast', (_, e) => {
    toasts.push(e.text)
    return { value: undefined }
  })
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('tool.call', () => ({ result: { content: 'build started' } }))
  // Stands for the engine: draws the hint line's end as the mod left it.
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>{e.component === 'PromptHint' ? `tail|${e.props.tail ?? ''}` : 'engine'}</Text>
  })
  const tail = async () => {
    const ui = await $.ui.mount({ ...HINT, surface: 'terminal' })
    const text = (await ui.find({ type: 'Text', text: /^tail\|/ }))?.text
    await ui.unmount()
    return text
  }

  await $.session.start({ cwd: 'd:/bo3/usermaps/zm_mymap', surface: 'terminal', isInteractive: true })
  await clock.settle()
  // no build yet: the line says nothing, and nothing needs fixing
  expect(await tail()).toBe('tail|')
  expect(notices).toEqual([])
  const quiet = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  expect(await quiet.find({ type: 'Text', text: /T7 Companion/ })).toBeFalsy()
  await quiet.unmount()

  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_mymap' } as never)
  await clock.settle()
  expect(runs.at(-1)).toEqual(['C:\\Users\\me\\AppData\\Local\\t7kb\\t7kb.exe', 'build', 'zm_mymap', '--status'])
  // the state still read is the previous build's: this one is starting
  expect(await tail()).toBe('tail|t7kb build zm_mymap: starting')

  state = RUNNING
  await clock.advance(6000)
  expect(await tail()).toBe('tail|t7kb build zm_mymap: light 0:03')
  const terminal = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  // the bar fills the band: 100 columns less the label (21), its gap (2) and
  // ' stage 2 of 3' (13) leaves 64 cells, about a third per stage
  expect((await terminal.find({ type: 'Text', text: /light/ }))?.text).toBe('zm_mymap · light 0:03')
  expect((await terminal.find({ type: 'Text', text: /^░+$/ }))?.text).toBe('░'.repeat(21))
  expect((await terminal.find({ type: 'Text', text: /stage/ }))?.text).toBe(' stage 2 of 3')
  await terminal.unmount()
  // elsewhere, Claude Code's own progress bar, a third full
  const desktop = await $.ui.mount({ ...ABOVE, surface: 'desktop' })
  expect((await desktop.find({ type: 'Text', text: /light/ }))?.text).toBe('zm_mymap · light 0:03 stage 2 of 3')
  await desktop.unmount()

  state = FAILED
  await clock.advance(3000)
  expect(toasts).toEqual(['t7kb build zm_mymap: link ✗ 3 errors'])
  expect(await tail()).toBe('tail|t7kb build zm_mymap: link ✗ 3 errors')
  const ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  // the bar is gone (the band's line for the call stays until Claude answers)
  expect(await ui.find({ type: 'Text', text: /^zm_mymap · / })).toBeFalsy()
  await ui.unmount()

  // the build ended: nothing more is read
  const reads = runs.length
  await clock.advance(30_000)
  expect(runs.length).toBe(reads)
})

test('a build the agent cancels says so, not that its stage has an error', () => {
  const base = { target: 'zm_mymap', isMod: false, toolsPath: null, sinceMs: 0 } as T7kbBuild
  expect(finishedText(toBuild(CANCELLED, NOW, base))).toBe('t7kb build zm_mymap: cancelled at light')
  expect(finishedText(toBuild(FAILED, NOW, base))).toBe('t7kb build zm_mymap: link ✗ 3 errors')
})

test('a stage shows its settings, its time against the last one, and a process that ended', () => {
  const base = { target: 'zm_mymap', isMod: false, toolsPath: null, sinceMs: 0 } as T7kbBuild
  const started = '2026-11-29T15:00:00+01:00' // NOW
  const plan: StagePlan[] = [
    { name: 'compile', args: { onlyents: 'true' } },
    { name: 'light', args: { quality: 'medium' }, last_seconds: 74.2, started, pid: 12, alive: true },
    { name: 'link', args: { language: 'english', fresh_xpak: 'true' }, last_seconds: 40 },
  ]
  const at = NOW + 72_000
  const b = toBuild({ ...RUNNING, plan }, at, base)
  expect(buildText(b, at)).toBe('t7kb build zm_mymap: light medium 1:12 / ~1:14')
  expect(buildText(b, at + 5000)).toBe('t7kb build zm_mymap: light medium 1:17 / ~1:14')
  expect(b.stages.map(s => s.settings)).toEqual(['onlyents', 'medium', 'fresh_xpak, english'])
  const local = new Date(NOW)
  const since = [local.getHours(), local.getMinutes()].map(n => String(n).padStart(2, '0')).join(':')
  expect(b.stages.map(s => stageTimeText(s, b, at))).toEqual(['0:02', `1:12 / ~1:14 · since ${since}`, '~0:40'])
  const gone = toBuild({ ...RUNNING, plan: plan.map(({ alive: _, ...p }) => p) }, at, base)
  expect(gone.stages.map(s => stageTimeText(s, gone, at))[1]).toBe(`1:12 / ~1:14 · since ${since} · its process has ended`)
  // an older t7kb gives no plan: the stage and its time alone
  const old = toBuild(RUNNING, at, base)
  expect(buildText(old, at)).toBe('t7kb build zm_mymap: light 1:09')
  expect(stageTimeText(toBuild(FAILED, at, base).stages[2]!, old, at)).toBe('0:03  3 errors')
})

test('a missing t7kb is a pinned warning, anywhere: the plugin runs its MCP server', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local', TA_TOOLS_PATH: 'D:\\BO3' })
  on('process.run', () => ({ deny: 'not found' }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  const notices: (string | undefined)[] = []
  on('ui.status', (_, e) => {
    notices.push(e.text)
    return { value: undefined }
  })

  await $.session.start({ cwd: 'C:/work/other-project', surface: 'terminal', isInteractive: true })
  await clock.settle()
  // drawn by the plugin, not as Claude Code's pinned line, which names the plugin's id
  expect(notices).toEqual([])
  for (const surface of ['terminal', 'desktop'] as const) {
    const ui = await $.ui.mount({ ...ABOVE, surface })
    expect((await ui.find({ type: 'Text', text: /T7 Companion/ }))?.text).toBe(
      '⚠ T7 Companion: t7kb binary is not installed. Run /t7kb:setup-or-update.',
    )
    await ui.unmount()
  }
})

test('a binary that differs from its plugin is a pinned warning, anywhere', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local' })
  on('process.run', () => ran('t7kb version 4.1.0\n'))
  const reads: string[] = []
  on('fs.read', (_, e) => {
    reads.push(e.path)
    return { value: JSON.stringify({ name: 't7kb', version: '4.3.0' }) }
  })
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  const notices: (string | undefined)[] = []
  on('ui.status', (_, e) => {
    notices.push(e.text)
    return { value: undefined }
  })

  await $.session.start({ cwd: 'C:/work/other-project', surface: 'terminal', isInteractive: true })
  await clock.settle()
  // the plugin's own manifest
  expect(reads).toHaveLength(1)
  expect(reads[0]).toMatch(/[\\/]\.claude-plugin[\\/]plugin\.json$/)
  expect(notices).toEqual([])
  const ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  expect((await ui.find({ type: 'Text', text: /T7 Companion/ }))?.text).toBe(
    '⚠ T7 Companion: t7kb binary is 4.1.0 while plugin version is 4.3.0. Run /t7kb:setup-or-update.',
  )
  await ui.unmount()
})

test('a build whose state never shows up is dropped after a minute', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local', TA_TOOLS_PATH: 'D:\\BO3' })
  on('process.run', (_, e) =>
    e.argv[1] === '--version' ? ran('t7kb version 4.3.0\n') : ran('', 1),
  )
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('tool.call', () => ({ result: { content: 'build started' } }))
  on('ui.status', () => ({ value: undefined }))

  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_new' } as never)
  await clock.settle()
  let ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  expect((await ui.find({ type: 'Text', text: /starting/ }))?.text).toBe('zm_new · starting')
  await ui.unmount()

  await clock.advance(63_000)
  ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /^zm_new · / })).toBeFalsy()
  await ui.unmount()
})

test('a build the agent waits for is followed too, and a refused call starts nothing', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local', TA_TOOLS_PATH: 'D:\\BO3' })
  on('process.run', (_, e) =>
    e.argv[1] === '--version' ? ran('t7kb version 4.3.0\n') : ran(JSON.stringify(RUNNING)),
  )
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('ui.status', () => ({ value: undefined }))
  on('tool.call', (_, e) =>
    (e as unknown as { name: string }).name === 'zm_refused' ? { deny: 'no' } : { result: { content: 'ok' } },
  )

  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_mymap', wait: true } as never)
  await clock.advance(3000)
  let ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  expect((await ui.find({ type: 'Text', text: /light/ }))?.text).toBe('zm_mymap · light 0:00')
  await ui.unmount()
  // the time counts on every second between two reads
  await clock.advance(2000)
  ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  expect((await ui.find({ type: 'Text', text: /light/ }))?.text).toBe('zm_mymap · light 0:02')
  await ui.unmount()

  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_refused' } as never)
  await clock.settle()
  ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  // refused: it started nothing, and the build followed before stays
  expect(await ui.find({ type: 'Text', text: /^zm_refused · / })).toBeFalsy()
  expect((await ui.find({ type: 'Text', text: /light/ }))?.text).toMatch(/^zm_mymap · light /)
  await ui.unmount()
})

test('a build call that fails keeps the build already followed', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local', TA_TOOLS_PATH: 'D:\\BO3' })
  on('process.run', (_, e) =>
    e.argv[1] === '--version' ? ran('t7kb version 4.3.0\n') : ran(JSON.stringify(RUNNING)),
  )
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('ui.status', () => ({ value: undefined }))
  let isRunning = false
  on('tool.call', () => {
    if (isRunning) return { result: { content: 'a build of zm_mymap runs already' }, isError: true }
    isRunning = true
    return { result: { content: 'started' } }
  })

  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_mymap' } as never)
  await clock.advance(3000)
  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_mymap', stages: 'link' } as never)
  await clock.advance(3000)
  const ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  expect((await ui.find({ type: 'Text', text: /light/ }))?.text).toBe('zm_mymap · light 0:03')
  await ui.unmount()
})

// Stands for `t7kb watch`'s output: what the test writes, the mod reads.
function pipe() {
  const items: (string | null)[] = []
  let wake: (() => void) | undefined
  const push = (item: string | null) => {
    items.push(item)
    wake?.()
  }
  return {
    write: (text: string) => push(text),
    close: () => push(null),
    async *read(): AsyncGenerator<string> {
      for (;;) {
        while (items.length === 0) await new Promise<void>(resolve => (wake = resolve))
        const item = items.shift()
        if (item === null || item === undefined) return
        yield item
      }
    },
  }
}

test('a session that works on no game, build or Radiant starts no watch', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local', TA_TOOLS_PATH: 'D:\\BO3' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('tool.call', () => ({ result: { content: 'ok' } }))
  on('skill.prompt', (_, e) => ({ text: e.text }))
  const spawns: string[][] = []
  on('process.spawn', async function* (_, e) {
    spawns.push([...e.argv])
    return { value: { code: 0, signal: null } }
  })

  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await $.tool.call({ tool: 'mcp__t7kb__search', query: 'perks' } as never)
  await $.skill.prompt({ skill: 't7kb:knowledge-base', text: 'how to search' } as never)
  await clock.settle()
  expect(spawns).toEqual([])

  // a skill on the work is enough: the person may build from the Launcher
  await $.skill.prompt({ skill: 't7kb:compiling', text: 'how to build' } as never)
  await clock.settle()
  expect(spawns).toEqual([['C:/Users/me/AppData/Local/t7kb/t7kb.exe', 'watch']])
})

test("t7kb's command on the game starts the watch as its tool does, however it is called", () => {
  for (const command of [
    't7kb build zm_mymap --stages link',
    '"C:/Users/me/AppData/Local/t7kb/t7kb.exe" map navmesh zm_mymap',
    '& "$env:LOCALAPPDATA\\t7kb\\t7kb.exe" radiant open zm_mymap',
    'T="/c/tools/t7kb.exe"; cd /d/BO3; $T build zm_mymap | tail -3',
    'cd /d/BO3 && "$T7KB" game log --tail 20',
  ]) {
    expect([command, isGameCommand(command)]).toEqual([command, true])
  }
  for (const command of [
    't7kb search "how to build a door"',
    't7kb gdt check source_data/zm_mymap.gdt',
    'go build -o t7kb.exe ./cmd/t7kb',
    'cd t7kb && go build ./...',
    'grep -rn t7kb docs | head',
    '$GO build ./...',
  ]) {
    expect([command, isGameCommand(command)]).toEqual([command, false])
  }
})

test('the watch starts with the first build, and its lines reach the agent idle or mid-turn', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local' })
  on('process.run', (_, e) =>
    e.argv[1] === '--version' ? ran('t7kb version 4.3.0\n') : ran(JSON.stringify(RUNNING)),
  )
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('ui.status', () => ({ value: undefined }))
  on('tool.call', () => ({ result: { content: 'started' } }))
  on('turn.start', (_, e) => ({ turnId: e.turnId }))
  on('turn.complete', () => ({ text: '' }))
  const child = pipe()
  const spawns: string[][] = []
  on('process.spawn', async function* (_, e) {
    spawns.push([...e.argv])
    expect(e.env).toEqual({ T7KB_WATCH_ABOUT: '1' })
    for await (const text of child.read()) yield { stream: 'stdout' as const, text }
    return { value: { code: 0, signal: null } }
  })
  const prompts: string[] = []
  on('prompt.submit', (_, e) => {
    prompts.push(e.text)
    return { text: e.text }
  })
  const rows: string[] = []
  on('session.append', (_, e, next) => {
    rows.push(e.message.content.map(block => String(block.text)).join(''))
    return next(e)
  })

  // opened outside the BO3 folder: the build is what starts it
  await $.session.start({ cwd: 'C:/work/other-project', surface: 'terminal', isInteractive: true })
  await clock.settle()
  expect(spawns).toEqual([])
  await $.tool.call({ tool: 'mcp__plugin_t7kb_t7kb__build', name: 'zm_mymap' } as never)
  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_mymap', status: true } as never)
  await clock.settle()
  // one watch for the session, the path in forward slashes
  expect(spawns).toEqual([['C:/Users/me/AppData/Local/t7kb/t7kb.exe', 'watch']])

  // idle: the lines said together, in pieces, start a turn as one message
  child.write('build of zm_mymap failed at link after 3s: 2 errors\nthe map links with')
  child.write(' lighting baked before its last compile\n')
  await clock.advance(500)
  expect(prompts).toEqual([
    't7kb watch:\nbuild of zm_mymap failed at link after 3s: 2 errors\nthe map links with lighting baked before its last compile',
  ])

  // a stage starting is for the person, whom the bar tells: no turn for it
  child.write('zm_mymap: compile started\n')
  await clock.advance(500)
  expect(prompts).toHaveLength(1)

  // mid-turn: a row the turn's next request carries, not a prompt, and a stage
  // starting is left out of it
  await $.turn.start({ text: 'fix it', turnId: 'turn-1' })
  child.write('zm_mymap: light started (medium; 74 s last time)\nthe game crashed\n')
  await clock.advance(500)
  expect(rows).toEqual(['t7kb watch:\nthe game crashed'])
  expect(prompts).toHaveLength(1)

  // the turn ended with no request after it: the row waits for the next turn,
  // so a prompt starts one, without saying the lines twice
  await $.turn.complete({ turnId: 'turn-1', answer: '', durationMs: 1, isAborted: false, reason: 'answer' } as never)
  await clock.settle()
  expect(prompts).toHaveLength(2)
  expect(prompts[1]).toMatch(/^t7kb watch said more after your last answer/)

  // a build the agent waited for: its call answered the report, and the
  // watch's line on its end is dropped, once
  for (const end of ["failed at link after 3s: 2 errors; build's status has the report", 'cancelled at link after 3s']) {
    await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_Waited', wait: true } as never)
    child.write(`build of zm_waited ${end}\n`)
    await clock.advance(500)
    expect(prompts).toHaveLength(2)
  }
  child.write('build of zm_waited finished ok in 9s: link\n')
  await clock.advance(500)
  expect(prompts.at(-1)).toBe('t7kb watch:\nbuild of zm_waited finished ok in 9s: link')
  child.close()
})

test("a stage's start is told apart from every other line of the watch", () => {
  for (const line of [
    'zm_mymap: gdt started',
    'zm_mymap: compile started (onlyents; 12 s last time)',
    'zm_mymap: light started (medium)',
    'mymod: link started (fresh_xpak, english; 5 s last time)',
    'zm_mymap: run started',
  ]) {
    expect(isStageStart(line)).toBe(true)
  }
  for (const line of [
    'build of zm_mymap finished ok in 9s: gdt, link',
    'zm_mymap loaded (console_mp.log line 912): no script error, no missing asset so far',
    'script error: zm_mymap: link started, console_mp.log line 12',
    'zm_mymap: link started again by hand',
    'zm_mymap: bake started',
  ]) {
    expect(isStageStart(line)).toBe(false)
  }
})

// A session that watches, with the plugin's store, which every session shares:
// what the test writes there stands for the other sessions.
function watchingSession(on: On) {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local' })
  // versioned, as the engine keeps it
  const store = new Map<string, { value: unknown; version: number }>()
  const held = (key: string) => store.get(key) ?? { value: undefined, version: 0 }
  on('store.get', (_, e) => (e.isVersioned ? held(e.key) : { value: held(e.key).value }))
  on('store.set', (_, e) => {
    const { version } = held(e.key)
    if (e.ifVersion !== undefined && e.ifVersion !== version) return { value: { isSet: false, version } }
    store.set(e.key, { value: e.value, version: version + 1 })
    return { value: e.ifVersion === undefined ? undefined : { isSet: true, version: version + 1 } }
  })
  const session = { id: 'session-a' }
  on('session.id', () => ({ value: session.id }))
  on('session.end', (_, e) => ({ sessionId: e.sessionId }))
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  // what every tool answers, for the test to set
  const tool = { answer: { result: { content: 'ok' } } as object }
  on('tool.call', () => tool.answer as never)
  on('skill.prompt', (_, e) => ({ text: e.text }))
  const child = pipe()
  on('process.spawn', async function* () {
    for await (const text of child.read()) yield { stream: 'stdout' as const, text }
    return { value: { code: 0, signal: null } }
  })
  const prompts: string[] = []
  on('prompt.submit', (_, e) => {
    prompts.push(e.text)
    return { text: e.text }
  })
  // the watch says `line`: the prompts it started, if any
  const say = async (line: string) => {
    const before = prompts.length
    child.write(`${line}\n`)
    await clock.advance(500)
    return prompts.slice(before)
  }
  const watchers = () => held('watchers').value
  // another session's own edit of the list
  const setWatchers = (ids: string[]) => store.set('watchers', { value: ids, version: held('watchers').version + 1 })
  return { session, tool, say, watchers, setWatchers, settle: () => clock.settle(), close: () => child.close() }
}

test('only the session that last worked on the game is told, and the one before it again once that one ends', async ($, on) => {
  const w = watchingSession(on)
  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await $.tool.call({ tool: 'mcp__plugin_t7kb_t7kb__game_log' } as never)
  expect(w.watchers()).toEqual(['session-a'])
  expect(await w.say('fatal error, console_mp.log line 12: Could not find zone')).toEqual([
    't7kb watch:\nfatal error, console_mp.log line 12: Could not find zone',
  ])

  // another session works on the game since: it is told, this one isn't
  w.setWatchers(['session-a', 'session-b'])
  expect(await w.say('link of zm_mymap failed with 2 error(s): a, b')).toEqual([])

  // that session ended: this one is told again
  w.setWatchers(['session-a'])
  expect(await w.say('BlackOps3.exe (pid 42) ended with exit code 0xC0000005')).toHaveLength(1)

  // back to the game here, through a skill, after another session did
  w.setWatchers(['session-a', 'session-b'])
  await $.skill.prompt({ skill: 't7kb:debugging', text: 'how to debug' } as never)
  expect(w.watchers()).toEqual(['session-b', 'session-a'])
  expect(await w.say('the game crashed')).toEqual(['t7kb watch:\nthe game crashed'])

  // this session ends: it leaves the list, and the one before it is told
  await $.session.end({ reason: 'prompt_input_exit', sessionId: 'session-a' } as never)
  expect(w.watchers()).toEqual(['session-b'])
  w.close()
})

test("a session that works on the game with t7kb's command alone is the one told", async ($, on) => {
  const w = watchingSession(on)
  await $.session.start({ cwd: 'C:/work', surface: 'terminal', isInteractive: true })
  w.setWatchers(['session-b']) // another session worked on the game before
  await $.tool.call({ tool: 'Bash', command: 'ls usermaps' } as never)
  expect(w.watchers()).toEqual(['session-b'])
  await $.tool.call({ tool: 'PowerShell', command: 't7kb build zm_mymap' } as never)
  expect(w.watchers()).toEqual(['session-b', 'session-a build:zm_mymap', 'session-a zm_mymap', 'session-a'])
  expect(await w.say('build of zm_mymap finished ok in 9s: link')).toEqual(['t7kb watch:\nbuild of zm_mymap finished ok in 9s: link'])
  w.close()
})

test('each session hears of what it works on: its build, its map, its mod, and no other', async ($, on) => {
  const w = watchingSession(on)
  const about = (line: string, ...keys: string[]) => w.say(JSON.stringify({ about: keys, line }))
  const told = (line: string) => [`t7kb watch:\n${line}`]
  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_Mine' } as never)
  // since, another session works on its own map, and is the last on the game
  w.setWatchers([...(w.watchers() as string[]), 'session-b build:zm_other', 'session-b zm_other', 'session-b'])
  expect(await about('build of zm_other finished ok', 'build:zm_other', 'zm_other')).toEqual([])
  expect(await about('build of zm_mine finished ok', 'build:zm_mine', 'zm_mine')).toEqual(told('build of zm_mine finished ok'))
  expect(await about('Radiant printed 1 error(s)', 'zm_mine')).toHaveLength(1)
  // about nothing anyone works on: the last session on the game
  expect(await about('link of usermaps/zm_third ok', 'zm_third')).toEqual([])
  expect(await about('the watch ended')).toEqual([])

  // the other session works on this map too: its game and its Radiant are the
  // other's to hear of, the build this one started stays its own
  w.setWatchers([...(w.watchers() as string[]), 'session-b zm_mine', 'session-b'])
  expect(await about('script error', 'zm_mine')).toEqual([])
  expect(await about('build of zm_mine failed', 'build:zm_mine', 'zm_mine')).toEqual(told('build of zm_mine failed'))

  // back on it here, by editing one of its scripts
  await $.tool.call({ tool: 'Edit', file_path: 'D:\\BO3\\usermaps\\zm_mine\\scripts\\zm\\zm_mine.gsc' } as never)
  expect(await about('script error', 'zm_mine')).toEqual(told('script error'))
  w.close()
})

test('a build refused as one runs already leaves that one to the session that started it', async ($, on) => {
  const w = watchingSession(on)
  w.tool.answer = { result: { content: 'a build of zm_mine runs already' }, isError: true }
  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  w.setWatchers(['session-b build:zm_mine', 'session-b zm_mine', 'session-b'])
  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_mine' } as never)
  expect(w.watchers()).toEqual(['session-b build:zm_mine', 'session-b zm_mine', 'session-b', 'session-a zm_mine', 'session-a'])
  await $.tool.call({ tool: 'Bash', command: 't7kb build --wait zm_mine' } as never)
  expect(w.watchers()).toEqual(['session-b build:zm_mine', 'session-b zm_mine', 'session-b', 'session-a zm_mine', 'session-a'])
  w.close()
})

for (const again of [
  { tool: 'mcp__t7kb__build', name: 'zm_mine' },
  { tool: 'PowerShell', command: 't7kb build zm_mine' },
]) {
  test(`a session's own build, refused a second time through ${again.tool}, is still its own`, async ($, on) => {
    const w = watchingSession(on)
    const ended = JSON.stringify({ about: ['build:zm_mine', 'zm_mine'], line: 'build of zm_mine finished ok in 9s: link' })
    await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
    await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_mine' } as never)
    w.tool.answer = { result: { content: 'a build of zm_mine runs already' }, isError: true }
    await $.tool.call(again as never)
    // another session works on the map before the build ends
    w.setWatchers([...(w.watchers() as string[]), 'session-b zm_mine', 'session-b'])
    expect(await w.say(ended)).toHaveLength(1)

    // that session builds it next: a call refused as that build runs takes nothing from it
    w.setWatchers([...(w.watchers() as string[]), 'session-b build:zm_mine', 'session-b'])
    await $.tool.call(again as never)
    expect(await w.say(ended)).toEqual([])
    w.close()
  })
}

test('the map a Radiant tool answers for is claimed, though the call names none', async ($, on) => {
  const w = watchingSession(on)
  w.tool.answer = { result: { content: [{ type: 'text', text: '{"map":"zm_Open.map","found":[]}' }] } }
  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await $.tool.call({ tool: 'mcp__t7kb__map_edit', ops: [] } as never)
  expect(w.watchers()).toEqual(['session-a zm_open', 'session-a'])
  w.close()
})

test('a script edited before the session works on the game claims nothing', async ($, on) => {
  const w = watchingSession(on)
  w.setWatchers(['session-b'])
  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await w.settle()
  await $.tool.call({ tool: 'Write', file_path: 'D:/BO3/mods/my_mod/scripts/a.gsc' } as never)
  expect(w.watchers()).toEqual(['session-b'])
  w.close()
})

test('what a call, a command, a file or an answer is about', () => {
  expect(toolClaims('mcp__t7kb__build', { name: 'ZM_A' })).toEqual(['build:zm_a', 'zm_a'])
  expect(toolClaims('mcp__t7kb__build', { name: 'zm_a', status: true })).toEqual(['zm_a'])
  expect(toolClaims('mcp__t7kb__build', { name: 'zm_a', cancel: true })).toEqual(['zm_a'])
  expect(toolClaims('mcp__t7kb__radiant_open', { map: 'D:\\BO3\\map_source\\zm\\zm_a.map' })).toEqual(['zm_a'])
  expect(toolClaims('mcp__t7kb__game_log', {})).toEqual([])
  expect(toolClaims('mcp__t7kb__game_restart', { map: 'zm_a' })).toEqual(['zm_a'])
  expect(toolClaims('mcp__t7kb__map_navmesh', { map: 'map_source/zm/' })).toEqual([])

  expect(commandClaims('t7kb build zm_a --stages link')).toEqual(['build:zm_a', 'zm_a'])
  expect(commandClaims('t7kb build zm_a --status; t7kb game log my_mod')).toEqual(['zm_a', 'my_mod'])
  expect(commandClaims('& $t radiant open "map_source/zm/zm_b.map"')).toEqual(['zm_b'])
  expect(commandClaims('t7kb map navmesh zm_c && t7kb map find --map=zm_d')).toEqual(['zm_c'])
  // its options first, a value of theirs told from the target where one is certain
  expect(commandClaims('t7kb build --wait zm_a 2>&1 | tail -5')).toEqual(['build:zm_a', 'zm_a'])
  expect(commandClaims('t7kb build --tools-path "D:/Black Ops 3/x" \'zm_a\' --stages link *> out.txt')).toEqual(['build:zm_a', 'zm_a'])
  expect(commandClaims('t7kb build --status zm_a')).toEqual(['zm_a'])
  expect(commandClaims('t7kb game restart zm_a; t7kb game command viewpos')).toEqual(['zm_a'])
  expect(commandClaims('t7kb game log --grep "error|zm_b; x" zm_a')).toEqual(['zm_a'])
  expect(commandClaims('t7kb map find --map zm_a --class light')).toEqual(['zm_a', 'light'])
  expect(commandClaims('t7kb game log 2>&1 | grep zm_b')).toEqual([])
  expect(commandClaims('t7kb game log\nt7kb build zm_a')).toEqual(['build:zm_a', 'zm_a'])

  expect(ownerOfFile('D:\\BO3\\usermaps\\ZM_A\\scripts\\zm\\a.gsc')).toBe('zm_a')
  expect(ownerOfFile('/d/BO3/mods/my_mod/zone_source/core_mod.zone')).toBe('my_mod')
  expect(ownerOfFile('D:/BO3/share/raw/scripts/zm/a.gsc')).toBeNull()

  expect(answeredMap('{\n  "map": "zm_a.map",\n  "found": []}')).toBe('zm_a')
  expect(answeredMap('{"map":""}')).toBeNull()
  expect(answeredMap(null)).toBeNull()
})

test("a line of the watch is read with what it's about, or as plain text", () => {
  expect(parseSaid('{"about":["build:zm_a","zm_a"],"line":"zm_a: link started"}')).toEqual({
    about: ['build:zm_a', 'zm_a'],
    line: 'zm_a: link started',
  })
  for (const text of ['zm_a loaded', '{"line":1,"about":[]}', '{"line":"x"}', 'null', '[1]']) {
    expect(parseSaid(text)).toEqual({ about: [], line: text })
  }
})

test('the list keeps the last to work on each thing last, and a session that ends gives it back', () => {
  const list = withClaims(withClaims(['old'], 'a', ['build:zm_x', 'zm_x']), 'b', ['zm_x'])
  expect(list).toEqual(['old', 'a build:zm_x', 'a zm_x', 'a', 'b zm_x', 'b'])
  expect(hearerOf(list, ['build:zm_x', 'zm_x'])).toBe('a')
  expect(hearerOf(list, ['zm_x'])).toBe('b')
  expect(hearerOf(list, ['zm_y', 'zm_x'])).toBe('b')
  expect(hearerOf(list, ['zm'])).toBe('b')
  expect(hearerOf(withClaims(list, 'a', []), [])).toBe('a')
  expect(hearerOf([], ['zm_x'])).toBeUndefined()
  expect(withClaims(list, 'a', ['zm_x'])).toEqual(['old', 'a build:zm_x', 'b zm_x', 'b', 'a zm_x', 'a'])
  expect(withoutStart(list, 'a', ['build:zm_x', 'zm_x'])).toEqual(['old', 'a zm_x', 'a', 'b zm_x', 'b'])
})

test('a /clear keeps the session told under its new id, and leaves its place in the list', async ($, on) => {
  const w = watchingSession(on)
  w.setWatchers(['session-z'])
  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await $.tool.call({ tool: 'mcp__t7kb__build', name: 'zm_mymap', status: true } as never)
  expect(w.watchers()).toEqual(['session-z', 'session-a zm_mymap', 'session-a'])

  // the clear ends the conversation, and the process goes on under a new id
  await $.session.end({ reason: 'clear', sessionId: 'session-a' } as never)
  w.session.id = 'session-a2'
  expect(w.watchers()).toEqual(['session-z', 'session-a zm_mymap', 'session-a'])
  expect(await w.say('the game crashed')).toEqual(['t7kb watch:\nthe game crashed'])

  // its next claim lists it under its new id, in its place
  w.setWatchers(['session-a zm_mymap', 'session-a', 'session-z'])
  await $.skill.prompt({ skill: 't7kb:mapping', text: 'how to map' } as never)
  expect(w.watchers()).toEqual(['session-a2 zm_mymap', 'session-z', 'session-a2'])

  // and its end takes it out, a /clear after its last claim included
  await $.session.end({ reason: 'clear', sessionId: 'session-a2' } as never)
  w.session.id = 'session-a3'
  await $.session.end({ reason: 'prompt_input_exit', sessionId: 'session-a3' } as never)
  expect(w.watchers()).toEqual(['session-z'])
  w.close()
})

test('a reload keeps the session where it was in the list; missing from it, the session goes first', async ($, on) => {
  const w = watchingSession(on)
  // the session watched before the reload
  on('state.get', (_, e, next) => (e.key === 'watch' ? { value: { value: true, version: 1 } } : next(e)))
  w.setWatchers(['session-b'])
  await $.session.start({ cwd: 'D:\\BO3', surface: 'terminal', isInteractive: true })
  await w.settle()
  expect(w.watchers()).toEqual(['session-a', 'session-b'])
  expect(await w.say('the game crashed')).toEqual([])
  w.setWatchers(['session-a'])
  expect(await w.say('the game crashed again')).toHaveLength(1)
  w.close()
})

test("t7kb's MCP server registered twice is a pinned warning, gone once one is removed", async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('fs.read', () => ({ value: JSON.stringify({ name: 't7kb', version: '4.3.0' }) }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  const tool = (name: string) => ({ name, description: '', isMcp: true }) as never
  let tools = [tool('Read'), tool('mcp__plugin_t7kb_t7kb__search'), tool('mcp__t7kb__search')]
  on('tool.list', () => ({ value: tools }))
  on('turn.start', (_, e) => ({ turnId: e.turnId }))
  let turns = 0
  // a turn's start reads the session's tools again
  const list = () => $.turn.start({ text: '', turnId: `turn-${++turns}` })
  const warning = async () => {
    const ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
    const text = (await ui.find({ type: 'Text', text: /T7 Companion/ }))?.text
    await ui.unmount()
    return text
  }

  await $.session.start({ cwd: 'C:/work/other-project', surface: 'terminal', isInteractive: true })
  await clock.settle()
  expect(await warning()).toMatch(/runs twice/)

  tools = [tool('Read'), tool('mcp__plugin_t7kb_t7kb__search')]
  await list()
  await clock.settle()
  expect(await warning()).toBeUndefined()

  tools = [tool('Read'), tool('mcp__plugin_t7kb_t7kb__search'), tool('mcp__t7kb__search')]
  await list()
  await clock.settle()
  expect(await warning()).toMatch(/^⚠ T7 Companion: t7kb's MCP server runs twice, .*Run \/t7kb:setup-or-update\.$/)
})

test('a map or a GDT edited as text is not refused: the agent is told of map_edit or gdt_edit, once per file', async ($, on) => {
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('tool.call', () => ({ result: { success: true } }) as never)
  const edit = (file_path: string) =>
    $.tool.call({ tool: 'Edit', file_path, old_string: 'a', new_string: 'b' } as never) as Promise<{
      deny?: string
      context?: readonly string[]
    }>

  const first = await edit('D:/BO3/map_source/zm/zm_mymap.map')
  expect(first.deny).toBeUndefined()
  expect(first.context).toHaveLength(1)
  expect(first.context?.[0]).toMatch(/^zm_mymap\.map was edited as text\. .*t7kb:map_edit.*t7kb:contribute/)
  // the same map, written another way: said already
  expect((await edit('d:\\BO3\\map_source\\zm\\ZM_MYMAP.map')).context).toBeUndefined()
  // a GDT: gdt_edit, and gdt_check to run now
  const gdt = await edit('D:\\BO3\\source_data\\zm_mymap.gdt')
  expect(gdt.deny).toBeUndefined()
  expect(gdt.context?.[0]).toMatch(/^zm_mymap\.gdt was edited as text\. t7kb:gdt_edit .*t7kb:gdt_check .*t7kb:contribute/)
  expect((await edit('D:/BO3/source_data/zm_mymap.gdt')).context).toBeUndefined()
  // any other file: nothing said
  expect((await edit('D:/BO3/usermaps/zm_mymap/scripts/zm/zm_mymap.gsc')).context).toBeUndefined()
})

const BACKDROP = {
  plugin: MOD,
  component: 'Backdrop',
  props: { scene: 'bo3', plugin: MOD, glass: { blur: 14, opacity: 0.72 } },
} as const

// Stands for the engine's theme: keeps what the mod set and cleared.
function themes(on: On) {
  const seen: { set: ThemeSetArgs[]; cleared: number } = { set: [], cleared: 0 }
  on('theme.set', (_, e) => {
    seen.set.push(e)
    return { value: { isDrawn: true, requestId: 'look' } }
  })
  on('theme.clear', () => {
    seen.cleared += 1
    return { value: { isDrawn: true, requestId: 'look' } }
  })
  return seen
}

test('the BO3 look turned on is set as the session starts, its scene drawn in the apps, its bar orange in the terminal', { options: { bo3_look: true } }, async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\Users\me\AppData\Local' })
  on('process.run', (_, e) => ran(e.argv[1] === '--version' ? 't7kb version 4.3.0\n' : JSON.stringify(RUNNING)))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('tool.call', () => ({ result: { content: 'build started' } }))
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>engine</Text>
  })
  const seen = themes(on)

  await $.session.start({ cwd: 'd:/bo3', surface: 'terminal', isInteractive: true })
  await clock.settle()
  expect(seen.set.length).toBe(1)
  const look = seen.set[0]
  expect(look?.backdrop).toEqual({ scene: 'bo3', glass: { blur: 14, opacity: 0.72 } })
  expect(look?.style?.UserMessage).toBeTruthy()
  // every color is one the apps paint: a wrong name paints nothing, silently
  const unpainted = checkColors(look?.colors).filter(
    line => line.startsWith("Desktop won't paint") || !/ \d+(\.\d+)?:1 /.test(line),
  )
  expect(unpainted).toEqual([])

  for (const surface of ['desktop', 'mobile'] as const) {
    const ui = await $.ui.mount({ ...BACKDROP, surface })
    expect(await ui.find({ type: 'Svg' })).toBeTruthy()
    await ui.unmount()
  }
  // another plugin's scene is left to it
  const other = await $.ui.mount({ ...BACKDROP, props: { ...BACKDROP.props, plugin: 'tide' }, surface: 'desktop' })
  expect(await other.find({ type: 'Svg' })).toBeFalsy()
  await other.unmount()

  await $.tool.call({ tool: 'mcp__plugin_t7kb_t7kb__build', name: 'zm_mymap' } as never)
  await clock.advance(6000)
  const bar = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
  expect((await bar.find({ type: 'Text', text: /^█+$/ }))?.props.color).toBe('#e37800')
  expect((await bar.find({ type: 'Text', text: /^░+$/ }))?.props.dimColor).toBe(true)
  await bar.unmount()
})

test('the BO3 look, off unless turned on, sets none, and takes away the one it set', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\Users\me\AppData\Local' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  mock.store(on, { 'look-answer': false })
  // the session wore the look when it was on
  let stored = { value: true as unknown, version: 1 }
  on('state.get', (_, e, next) => (e.key === 'look' ? { value: stored } : next(e)))
  on('state.set', (_, e, next) => {
    if (e.key !== 'look') return next(e)
    if (e.ifVersion !== undefined && e.ifVersion !== stored.version) return { value: { isSet: false, version: stored.version } }
    stored = { value: e.value, version: stored.version + 1 }
    return { value: { isSet: true, version: stored.version } }
  })
  const seen = themes(on)
  const logs: string[] = []
  on('ui.log', (_, e) => {
    logs.push(e.text)
    return { value: undefined }
  })

  await $.session.start({ cwd: 'd:/bo3', surface: 'desktop', isInteractive: true })
  await clock.settle()
  expect(seen.set).toEqual([])
  expect(logs).toEqual([])
  expect(seen.cleared).toBe(1)
  expect(stored.value).toBe(false)
})

type T = Parameters<Parameters<typeof test>[1]>[0]

// The look's question answered with `answer`, or its dialog closed (null):
// what was asked.
function answering(on: On, answer: string | null) {
  const asked: { question: string; header: string; options: { label: string }[] }[] = []
  on('tool.call', { tool: 'AskUserQuestion' }, (_, e) => {
    const { questions } = e as unknown as { questions: typeof asked }
    asked.push(...questions)
    if (answer === null) return { deny: 'closed' }
    return { result: { questions, answers: { [questions[0]?.question ?? '']: answer } } } as never
  })
  return asked
}

// The plugin's store holding `entries`, and the options the plugin sets.
function lookState(on: On, entries: Record<string, unknown> = {}) {
  const store = new Map(Object.entries(entries))
  on('store.get', (_, e) => ({ value: store.get(e.key) }))
  on('store.set', (_, e) => {
    store.set(e.key, e.value)
    return { value: undefined }
  })
  const set: [string, unknown][] = []
  on('config.set', (_, e) => {
    set.push([e.key, e.value])
    return { value: e.value }
  })
  return { store, set }
}

// A session's start: in the terminal, or in an app (the SDK, no surface yet).
async function startLook($: T, on: On, isInteractive = true) {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  await $.session.start({ cwd: 'd:/bo3', surface: isInteractive ? 'terminal' : null, isInteractive })
  await clock.settle()
}

// The person sends a message, the session drawn on `surfaces`: what the
// agent is told with it.
function prompting(on: On) {
  const where = { surfaces: [] as string[] }
  on('session.surfaces', () => ({ value: where.surfaces }) as never)
  on('classic.UserPromptSubmit', () => ({}))
  const send = async ($: T, ...surfaces: string[]) => {
    where.surfaces = surfaces
    return (await $.classic.UserPromptSubmit({ prompt: 'hi' } as never)).additionalContext ?? []
  }
  return send
}

// The agent asks the look's question, under `header`.
async function agentAsks($: T, header = 'BO3 look') {
  const questions = [
    { question: APP_QUESTION, header, options: LOOK_CHOICES.map(label => ({ label, description: '' })), multiSelect: false },
  ]
  await $.tool.call({ tool: 'AskUserQuestion', tool_use_id: 'q1', questions } as never)
}

test('in the terminal, the plugin asks as the session opens, saying what the look does there; a yes turns it on and is kept', async ($, on) => {
  const asked = answering(on, LOOK_CHOICES[0])
  const { store, set } = lookState(on)
  await startLook($, on)
  expect(asked).toHaveLength(1)
  expect(asked[0]?.header).toBe('BO3 look')
  expect(asked[0]?.question).toBe(TERMINAL_QUESTION)
  expect(TERMINAL_QUESTION).toMatch(/In the terminal: .*logo.*build bar.*In the desktop app: .*\/config.*\?$/)
  expect(asked[0]?.options.map(option => option.label)).toEqual([...LOOK_CHOICES])
  expect(set).toEqual([['t7kb.bo3_look', true]])
  expect(store.get('look-answer')).toBe(true)
})

test("in the terminal, a no is kept and the look stays off", async ($, on) => {
  const asked = answering(on, LOOK_CHOICES[1])
  const { store, set } = lookState(on)
  await startLook($, on)
  expect(asked).toHaveLength(1)
  expect(set).toEqual([])
  expect(store.get('look-answer')).toBe(false)
})

test('a dialog closed unanswered keeps nothing, so the next start asks again', async ($, on) => {
  const asked = answering(on, null)
  const { store, set } = lookState(on)
  await startLook($, on)
  expect(asked).toHaveLength(1)
  expect(set).toEqual([])
  expect(store.has('look-answer')).toBe(false)
})

test('once answered, a session asks no more', async ($, on) => {
  const asked = answering(on, LOOK_CHOICES[0])
  lookState(on, { 'look-answer': false })
  await startLook($, on)
  expect(asked).toEqual([])
})

test('with the BO3 look already on, a session asks nothing', { options: { bo3_look: true } }, async ($, on) => {
  const asked = answering(on, LOOK_CHOICES[1])
  lookState(on)
  themes(on)
  await startLook($, on)
  expect(asked).toEqual([])
})

test("a session of the apps gets no dialog of the plugin's, which the apps don't draw", async ($, on) => {
  const asked = answering(on, LOOK_CHOICES[0])
  lookState(on)
  await startLook($, on, false)
  expect(asked).toEqual([])
})

test('in the desktop or mobile app, the agent is told with the first message to ask, saying what the look does there', async ($, on) => {
  lookState(on)
  const send = prompting(on)
  // the terminal asked already; a -p run draws on no surface
  expect(await send($, 'terminal')).toEqual([])
  expect(await send($, 'terminal', 'mobile')).toEqual([])
  expect(await send($)).toEqual([])
  expect(await send($, 'desktop')).toEqual([LOOK_NOTE])
  expect(LOOK_NOTE).toContain(APP_QUESTION)
  expect(LOOK_NOTE).toMatch(/AskUserQuestion.*header "BO3 look".*"Turn it on" and "No, keep Claude Code's look"/)
  expect(APP_QUESTION).toMatch(/In the desktop app: .*mobile app.*In the terminal: .*\/config.*\?$/)
  // once a session
  expect(await send($, 'desktop')).toEqual([])
})

test("asked once a session, either way: after the terminal's dialog, closed, an app's message adds nothing", async ($, on) => {
  const asked = answering(on, null)
  lookState(on)
  const send = prompting(on)
  // the mark is kept in the session's state, which a reload of the plugin keeps
  const marked: unknown[] = []
  on('state.set', (_, e, next) => {
    if (e.key === 'lookAsked') marked.push(e.value)
    return next(e)
  })
  await startLook($, on)
  expect(asked).toHaveLength(1)
  expect(marked).toEqual([true])
  expect(await send($, 'desktop')).toEqual([])
})

test('once answered, the agent is told nothing', async ($, on) => {
  lookState(on, { 'look-answer': true })
  const send = prompting(on)
  expect(await send($, 'desktop')).toEqual([])
})

test('with the BO3 look on, the agent is told nothing', { options: { bo3_look: true } }, async ($, on) => {
  lookState(on)
  const send = prompting(on)
  expect(await send($, 'mobile')).toEqual([])
})

test("a yes to the agent's question turns the look on, and is kept", async ($, on) => {
  answering(on, LOOK_CHOICES[0])
  const { store, set } = lookState(on)
  await agentAsks($)
  expect(set).toEqual([['t7kb.bo3_look', true]])
  expect(store.get('look-answer')).toBe(true)
})

test("a no to the agent's question is kept, and the look stays off", async ($, on) => {
  answering(on, LOOK_CHOICES[1])
  const { store, set } = lookState(on)
  await agentAsks($)
  expect(set).toEqual([])
  expect(store.get('look-answer')).toBe(false)
})

test("the agent's question closed keeps nothing", async ($, on) => {
  answering(on, null)
  const { store, set } = lookState(on)
  await agentAsks($)
  expect(set).toEqual([])
  expect(store.has('look-answer')).toBe(false)
})

test("an answer typed in other words keeps nothing either", async ($, on) => {
  answering(on, 'Maybe later')
  const { store, set } = lookState(on)
  await agentAsks($)
  expect(set).toEqual([])
  expect(store.has('look-answer')).toBe(false)
})

test("the agent's other questions are left alone", async ($, on) => {
  answering(on, LOOK_CHOICES[0])
  const { store, set } = lookState(on)
  await agentAsks($, 'Library')
  expect(set).toEqual([])
  expect(store.has('look-answer')).toBe(false)
})

// Each terminal site with Claude Code's own drawing beneath: the engine's
// words, so a test sees what the mod handed on.
function engineRows(on: On) {
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    const props = e.props as { word?: string; text?: string; source?: string }
    return <Text>{`${e.component}|${props.word ?? props.text ?? props.source ?? ''}`}</Text>
  })
}

const SITES = {
  Welcome: { version: '2.1.332', model: 'Opus 5.5', plan: 'Claude Pro', cwd: 'D:/BO3', agent: null, isLive: true },
  Spinner: { word: 'Sauteing', message: null, suffix: '…', mode: 'thinking' },
  TurnDuration: { word: 'Baked', durationMs: 3000 },
  UserMessage: { text: 'build zm_mymap', origin: { kind: 'composer' }, isExpanded: false },
  AssistantMessage: { text: 'Built.', isFirstOfReply: true },
  CodeBlock: { language: 'gsc', source: 'level thread main();', isClosed: true },
  StatusLine: { text: null, isManaged: false, isWorking: false, maxRows: 3, columns: 100 },
  Underlay: { columns: 120, rows: 40, isWorking: false, view: {} },
} as const

test('the BO3 look redraws the terminal: underlay, welcome, working words, rows, code and status', { options: { bo3_look: true } }, async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  engineRows(on)
  const site = (component: keyof typeof SITES) =>
    $.ui.mount({ plugin: MOD, surface: 'terminal', component, props: SITES[component] } as never)

  const welcome = await site('Welcome')
  expect(await welcome.find({ type: 'Text', text: 'T7 Companion' })).toBeTruthy()
  expect(await welcome.find({ type: 'Text', text: 'Claude Code v2.1.332' })).toBeTruthy()
  await welcome.unmount()

  // Claude Code's words give way to BO3's, the same for the same word
  const spinner = await site('Spinner')
  const word = (await spinner.find({ type: 'Text', text: /^Spinner\|/ }))?.text.split('|')[1]
  expect(WORKING).toContain(word)
  await spinner.unmount()
  const turn = await site('TurnDuration')
  expect(DONE).toContain((await turn.find({ type: 'Text', text: /^TurnDuration\|/ }))?.text.split('|')[1])
  await turn.unmount()

  // the person's prompt keeps its row, beside a solid orange bar
  const prompt = await site('UserMessage')
  expect(await prompt.find({ type: 'Text', text: 'UserMessage|build zm_mymap' })).toBeTruthy()
  expect((await prompt.findAll({ type: 'Box' })).some(box => box.props.backgroundColor === '#e37800')).toBe(true)
  await prompt.unmount()

  const reply = await site('AssistantMessage')
  expect(await reply.find({ type: 'Text', text: '┌' })).toBeTruthy()
  expect(await reply.find({ type: 'Text', text: '┘' })).toBeTruthy()
  await reply.unmount()

  // a code block between two rules, its lines left alone
  const code = await site('CodeBlock')
  expect(await code.find({ type: 'Text', text: /^╱─ gsc ─+$/ })).toBeTruthy()
  expect(await code.find({ type: 'Text', text: 'CodeBlock|level thread main();' })).toBeTruthy()
  await code.unmount()

  const status = await site('StatusLine')
  // what the plugin follows, then a tip
  expect((await status.find({ type: 'Text', text: /T7 Companion/ }))?.text).toMatch(/^◢ T7 Companion {2}tip: \S/)
  await status.unmount()

  // the underlay's embers, orange, rising as the steps go by
  const underlay = await site('Underlay')
  const embers = async () =>
    (await underlay.findAll({ type: 'Text' })).filter(text => text.props.color === '#e37800').map(text => text.text)
  expect(await embers()).toHaveLength(20)
  const tops = async () => (await underlay.findAll({ type: 'Box' })).map(box => box.props.top)
  const before = await tops()
  await clock.advance(400 * 7)
  expect(await tops()).not.toEqual(before)
  await underlay.unmount()
})

test('the BO3 look, off unless turned on, leaves the terminal as Claude Code draws it', async ($, on) => {
  engineRows(on)
  for (const component of ['Spinner', 'TurnDuration', 'UserMessage'] as const) {
    const ui = await $.ui.mount({ plugin: MOD, surface: 'terminal', component, props: SITES[component] } as never)
    const [only, ...more] = await ui.findAll({ type: 'Text' })
    expect(more).toEqual([])
    expect(only?.text).toBe(`${component}|${component === 'UserMessage' ? 'build zm_mymap' : SITES[component].word}`)
    await ui.unmount()
  }
})


test('/t7kb:look sets the look again and says where the session draws and why nothing does', { options: { bo3_look: true } }, async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\Users\me\AppData\Local' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('session.surfaces', () => ({ value: ['terminal', 'mobile'] }))
  on('theme.set', () => ({ value: { isDrawn: false, reason: 'no client that draws themes is attached' } }))

  await $.session.start({ cwd: 'd:/bo3', surface: 'terminal', isInteractive: true })
  await clock.settle()
  const ran2 = await $.command.run({ command: 'look' } as never)
  expect((ran2 as { text?: string }).text).toBe(
    'Drawing on: terminal, mobile. The BO3 look is set, but nothing draws it: no client that draws themes is attached.',
  )
})

// t7kb's own answers, as its CLI printed them on 2026-12-03.
const BUILD_REPORT = JSON.stringify({
  target: 'zm_tranzit_bus',
  done: true,
  report: {
    target: 'zm_tranzit_bus',
    kind: 'usermap',
    ok: true,
    stages: [
      { name: 'gdt', ok: true, seconds: 1.6 },
      { name: 'compile', ok: true, seconds: 1.3, note: 'wrote zm_tranzit_bus.d3dbsp' },
      { name: 'light', ok: true, seconds: 10, note: 'wrote zm_tranzit_bus.led' },
      { name: 'link', ok: true, seconds: 7.1 },
    ],
  },
})
const GDT_CHECK = JSON.stringify({
  file: 'source_data/_charred_zombies.gdt',
  assets_checked: 31,
  errors: 1,
  warnings: 1,
  assets_with_issues: [
    { asset: 'archetype_charred_zombie', type: 'aitype', issues: [{ level: 'warning', field: 'painTolerance', message: "0 is outside APE's slider range 5000..10000" }] },
    { asset: 'c_zom_charred_zombie', type: 'character', issues: [{ level: 'error', field: 'model', message: 'xmodel "c_zom_x" is in no GDT' }] },
  ],
})
const SEARCH = [
  'Guides, threads and docs',
  '1. forums-ugx::ugx-forums-modding-13365  (source: forums-ugx, reliability: 0.60)',
  '   Pack-a-Punch camo not showing up on custom gun when pack-a-punched',
  '   # Pack-a-Punch camo not showing up … ',
  '2. discord-bo3modtools::general_1  (source: discord-bo3modtools, reliability: 0.25)',
  '   Creating custom pack a punch camo and perks',
  'Code and data files (scripts, mod-tools files, entity and asset definitions)',
  '3. source-scripts::scripts/zm/_zm_pack_a_punch.gsc  (source: source-scripts, reliability: 0.95)',
  '   scripts/zm/_zm_pack_a_punch.gsc',
].join('\n')
const PAGE = [
  '# Pack-a-Punch camo not showing up on custom gun',
  '',
  'doc_id: forums-ugx::ugx-forums-modding-13365',
  'source: forums-ugx  ·  reliability: 0.60',
  '',
  'the body',
  '',
  '[truncated: characters 0–16000 of 48000 shown. For the next part, call get with doc_id "x" and offset 16000.]',
].join('\n')

test('t7kb answers read as one line each, whose marks tell each state by shape', async ($, on) => {
  const build = buildCard(BUILD_REPORT)
  expect(build?.title).toBe('build zm_tranzit_bus · usermap')
  expect(build?.rows.map(r => r.mark)).toEqual(['✓', '✓', '✓', '✓'])
  expect(build?.foot).toBe('✓ built in 0:20')

  // the error first, then the warning
  const gdt = gdtCard(GDT_CHECK)
  expect(gdt?.rows.map(r => `${r.mark} ${r.text}`)).toEqual(['✗ c_zom_charred_zombie.model', '▲ archetype_charred_zombie.painTolerance'])
  expect(gdt?.foot).toBe('31 assets · 1 error · 1 warning')

  // a search and a page read, as the knowledge base's card lists them
  const hits = parseHits(SEARCH)
  expect(hits?.map(h => [h.rank, h.source, h.reliability, h.isCode])).toEqual([
    [1, 'forums-ugx', 0.6, false],
    [2, 'discord-bo3modtools', 0.25, false],
    [3, 'source-scripts', 0.95, true],
  ])
  const page = parseRead(PAGE)
  expect(page).toEqual({
    title: 'Pack-a-Punch camo not showing up on custom gun',
    source: 'forums-ugx',
    reliability: 0.6,
    from: 0,
    to: 16000,
    of: 48000,
  })
  // each call as the band lists it: its mark, what it was about, what it found
  const tool = (name: string) => `mcp__plugin_t7kb_t7kb__${name}`
  const out = (text: string) => [{ type: 'text', text }]
  const lines = [
    doneLine('1', tool('search'), { query: 'pap camo' }, false, out(SEARCH)),
    doneLine('2', tool('get'), { doc_id: 'forums-ugx::x' }, false, out(PAGE)),
    doneLine('3', tool('gdt_check'), { file: 'source_data/_charred_zombies.gdt' }, false, out(GDT_CHECK)),
    doneLine('4', tool('build'), { name: 'zm_tranzit_bus', wait: true }, false, out(BUILD_REPORT)),
    doneLine('5', tool('map_find'), { query: 'zbarrier' }, true, null),
    runningLine('6', tool('search'), { query: 'camo material' }),
  ]
  expect(lines.map(l => [l.mark, l.text, l.right])).toEqual([
    ['⌕', 'pap camo', '3 hits'],
    ['▤', 'Pack-a-Punch camo not showing up on custom gun', 'forums-ugx'],
    ['✗', 'gdt_check source_data/_charred_zombies.gdt', '✗1 ▲1'],
    ['✓', 'zm_tranzit_bus', '✓ built in 0:20'],
    ['✗', 'zbarrier', 'map_find failed'],
    ['◐', 'camo material', 'searching…'],
  ])
  // a run of calls keeps one line in the transcript
  expect(summaryOf(lines)).toBe(
    't7kb · 1 search · 1 doc read · gdt_check ✗1 ▲1 · build ✓ built in 0:20 · map_find map_find failed',
  )
  // not a t7kb answer: no card
  expect(buildCard('build started')).toBeNull()

  // under the tool's row, its summary; its raw JSON hidden; ctrl+o keeps it raw
  on('ui.render', ($, e) => $.ui.resolve(e).Text({ children: `${e.component} raw` }))
  const output = [{ type: 'text', text: BUILD_REPORT }]
  const use = { tool: 'mcp__plugin_t7kb_t7kb__build', input: { name: 'zm_tranzit_bus' }, isRunning: false, isErrored: false, isInterrupted: false, output }
  const row = await $.ui.mount({ plugin: MOD, surface: 'terminal', component: 'ToolUse', props: use } as never)
  expect(await row.find({ type: 'Text', text: 'ToolUse raw' })).toBeTruthy()
  expect(await row.find({ type: 'Text', text: '  t7kb · build ✓ built in 0:20' })).toBeTruthy()
  await row.unmount()
  const result = { tool: 'mcp__plugin_t7kb_t7kb__build', output, isErrored: false }
  const hidden = await $.ui.mount({ plugin: MOD, surface: 'terminal', component: 'ToolResult', props: result } as never)
  expect(await hidden.find({ type: 'Text', text: 'ToolResult raw' })).toBeFalsy()
  await hidden.unmount()
  const raw = await $.ui.mount({ plugin: MOD, surface: 'terminal', component: 'ToolResult', props: { ...result, isExpanded: true } } as never)
  expect(await raw.find({ type: 'Text', text: 'ToolResult raw' })).toBeTruthy()
})

test("the T7 Companion panel lists the turn's calls, each unfolding on a press into what it found", async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('tool.list', () => ({ value: [] }))
  on('turn.start', (_, e) => ({ turnId: e.turnId }))
  on('tool.call', () => ({ result: SEARCH, text: SEARCH }))
  const PANE = {
    plugin: MOD,
    component: 'Pane',
    requestId: 't7kb-panel',
    props: { title: 'T7 Companion', isFocused: false, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 40 }, view: {} },
  } as const

  await $.session.start({ cwd: 'd:/bo3', surface: 'terminal', isInteractive: true })
  const empty = await $.ui.mount({ ...PANE, surface: 'terminal' } as never)
  expect(await empty.find({ type: 'Text', text: /No t7kb call yet this turn/ })).toBeTruthy()
  await empty.unmount()

  await $.turn.start({ text: 'find pap camos', turnId: 't1' })
  await $.tool.call({ tool: 'mcp__plugin_t7kb_t7kb__search', tool_use_id: 'c1', query: 'pap camo' } as never)
  await clock.settle()
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' } as never)
  // the call's text, and at the right what it found
  expect(await ui.find({ type: 'Text', text: '▸ ⌕ pap camo' })).toBeTruthy()
  expect(await ui.find({ type: 'Text', text: '3 hits' })).toBeTruthy()
  expect(await ui.find({ type: 'Text', text: /Creating custom pack a punch camo/ })).toBeFalsy()
  // a press unfolds what the search found: each hit, its source and reliability
  await ui.press({ key: 'call:c1' })
  expect(await ui.find({ type: 'Text', text: /^▾ ⌕ pap camo/ })).toBeTruthy()
  expect(await ui.find({ type: 'Text', text: '· Creating custom pack a punch camo and perks' })).toBeTruthy()
  expect(await ui.find({ type: 'Text', text: 'discord-bo3modtools ▰▱▱▱▱' })).toBeTruthy()
  // the build section folds on a press
  expect(await ui.find({ type: 'Text', text: '  No build yet.' })).toBeTruthy()
  await ui.press({ key: 'section:build' })
  expect(await ui.find({ type: 'Text', text: '  No build yet.' })).toBeFalsy()
  await ui.unmount()
})

test('a folded run of t7kb calls keeps one line saying what they found', async ($, on) => {
  on('ui.render', ($, e) => $.ui.resolve(e).Text({ children: 'Called plugin:t7kb:t7kb 2 times' }))
  const call = (tool: string, output: unknown) => ({ tool, input: {}, isRunning: false, isErrored: false, isInterrupted: false, output })
  const props = {
    calls: [
      { ...call('mcp__plugin_t7kb_t7kb__search', [{ type: 'text', text: SEARCH }]), input: { query: 'pap camo' } },
      { ...call('mcp__plugin_t7kb_t7kb__get', [{ type: 'text', text: PAGE }]), input: { doc_id: 'forums-ugx::x' } },
      { ...call('mcp__plugin_t7kb_t7kb__gdt_check', GDT_CHECK), input: { file: 'source_data/_charred_zombies.gdt' } },
    ],
    isActive: false,
    isExpanded: false,
  }
  const group = await $.ui.mount({ plugin: MOD, surface: 'terminal', component: 'ToolGroup', props } as never)
  expect(await group.find({ type: 'Text', text: 'Called plugin:t7kb:t7kb 2 times' })).toBeTruthy()
  expect(await group.find({ type: 'Text', text: '  t7kb · 1 search · 1 doc read · gdt_check ✗1 ▲1' })).toBeTruthy()
  await group.unmount()
})

// The GDT tools' answers, as t7kb printed them on this install on 2026-12-03
// (gdt_edit's from its code: the classifier kept even a dry run off the GDT).
test('each GDT tool answers with a card: an asset, its GDTs, its references, its schema, an edit', () => {
  const get = gdtGetCard(
    JSON.stringify({
      asset: 'archetype_charred_zombie',
      file: 'source_data/_charred_zombies.gdt',
      line: 2,
      type: 'aitype',
      stock: false,
      own_fields: { accuracy: '1', archetype: 'zombie', behaviorTreeName: 'zm_zombie.ai_bt' },
      hidden: '110 empty, zero or default-valued fields not shown (pass all=true)',
      issues: [{ level: 'warning', field: 'painTolerance', message: "0 is outside APE's slider range 5000..10000" }],
    }),
  )
  expect(get?.title).toBe('asset archetype_charred_zombie')
  expect(get?.rows.map(r => [r.mark, r.text, r.right ?? ''])).toEqual([
    ['●', 'aitype', 'source_data/_charred_zombies.gdt:2'],
    ['·', 'accuracy          1', ''],
    ['·', 'archetype         zombie', ''],
    ['·', 'behaviorTreeName  zm_zombie.ai_bt', ''],
    ['▲', 'painTolerance', ''],
  ])
  expect(get?.foot).toBe('0 errors · 1 warning')

  const find = gdtFindCard(
    JSON.stringify({ asset: 'c_zom_charred_zombie', definitions: [{ file: 'source_data/_charred_zombies.gdt', line: 166, type: 'character', stock: false }] }),
  )
  expect(find?.rows.map(r => [r.mark, r.text, r.right])).toEqual([['●', 'source_data/_charred_zombies.gdt:166', 'character']])
  expect(gdtFindCard(JSON.stringify({ asset: 'x', definitions: [] }))?.rows[0]?.mark).toBe('✗')

  const refs = gdtRefsCard(
    JSON.stringify({
      asset: 'c_zom_charred_zombie',
      count: 1,
      note: 'GDT fields, derived assets, and the materials inside xmodel LOD files; zone and script mentions are not searched',
      referenced_by: [{ file: 'source_data/_charred_zombies.gdt', line: 2, asset: 'archetype_charred_zombie', type: 'aitype', field: 'character1' }],
    }),
  )
  expect(refs?.rows.map(r => [r.mark, r.text, r.right ?? ''])).toEqual([
    ['◆', 'referenced by 1 asset', ''],
    ['·', 'archetype_charred_zombie.character1', 'aitype  source_data/_charred_zombies.gdt:2'],
  ])

  const schema = gdtSchemaCard(
    JSON.stringify({
      type: 'material',
      count: 2,
      deffile: 'deffiles/material.awi',
      entries: [
        { name: 'colorMap', kind: 'AssetCombo', asset_type: 'image', title: 'Color Map' },
        { name: 'materialType', kind: 'Combo', default: 'lit', title: 'Material Type' },
      ],
      techset: {
        material_type: 'lit',
        category: 'Geometry',
        textures: [{ name: 'colorMap', gdt_field: 'colorMap', default_image: '$white_diffuse', semantic: 'diffuseMap' }],
      },
    }),
  )
  expect(schema?.title).toBe('schema material · lit')
  expect(schema?.rows.map(r => [r.mark, r.text, r.right ?? ''])).toEqual([
    ['◆', '1 texture slot', 'Geometry'],
    ['▣', 'colorMap', 'diffuseMap  $white_diffuse'],
    ['◆', '2 fields', 'deffiles/material.awi'],
    ['·', 'colorMap    ', 'AssetCombo → image'],
    ['·', 'materialType', 'Combo = lit'],
  ])

  // a dry run says so; each change by its shape
  const edit = gdtEditCard(
    JSON.stringify({
      file: 'source_data/_charred_zombies.gdt',
      asset: 'archetype_charred_zombie',
      type: 'aitype',
      created: false,
      changes: ['~ painTolerance: "0" -> "6000"', '+ accuracy = "0.8"', '- radiantModel'],
      issues: [],
      written: false,
    }),
  )
  expect(edit?.rows.map(r => [r.mark, r.text, r.right ?? ''])).toEqual([
    ['~', 'painTolerance', '0 → 6000'],
    ['+', 'accuracy', '0.8'],
    ['−', 'radiantModel', ''],
  ])
  expect(edit?.foot).toBe('○ dry run: nothing saved yet (write=true saves it)')
  const batch = gdtEditCard(
    JSON.stringify({
      file: 'source_data/my_map.gdt',
      errors: 0,
      written: true,
      results: [
        { asset: 'mtl_wall', type: 'material', created: true, changes: ['+ asset "mtl_wall" (4 fields)'], issues: [], written: true },
        { asset: 'i_wall_c', type: 'image', created: true, changes: ['+ asset "i_wall_c" (3 fields)'], issues: [], written: true },
      ],
    }),
  )
  expect(batch?.title).toBe('edit source_data/my_map.gdt · 2 assets')
  expect(batch?.foot).toBe('✓ saved to source_data/my_map.gdt')
})

test("the band above the prompt lists the turn's t7kb calls while Claude works, and lets them go once it answers", async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\\Users\\me\\AppData\\Local' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('tool.list', () => ({ value: [] }))
  on('turn.start', (_, e) => ({ turnId: e.turnId }))
  on('turn.complete', () => ({ text: '' }))
  let answer: (v: unknown) => void = () => undefined
  on('tool.call', async (_, e) => {
    if (e.tool.endsWith('__search')) return { result: SEARCH, text: SEARCH }
    // the second call answers when the test says
    return new Promise(resolve => (answer = resolve)) as never
  })
  on('ui.render', ($, e) => $.ui.resolve(e).Text({ children: 'engine' }))
  const band = async () => {
    const ui = await $.ui.mount({ ...ABOVE, surface: 'terminal' })
    const texts = (await ui.findAll({ type: 'Text' })).map(text => text.text)
    await ui.unmount()
    // the stand-in engine's own row is drawn beside the plugin's
    return texts.length > 1 ? texts.filter(text => text !== 'engine') : texts
  }

  await $.session.start({ cwd: 'd:/bo3', surface: 'terminal', isInteractive: true })
  await $.turn.start({ text: 'find pap camos', turnId: 't1' })
  await $.tool.call({ tool: 'mcp__plugin_t7kb_t7kb__search', tool_use_id: 'c1', query: 'pap camo' } as never)
  const reading = $.tool.call({ tool: 'mcp__plugin_t7kb_t7kb__get', tool_use_id: 'c2', doc_id: 'forums-ugx::x' } as never)
  await clock.settle()
  expect(await band()).toEqual(['t7kb · this turn', '⌕ pap camo', '3 hits', '◐ forums-ugx::x', 'reading…'])
  // its mark turns while it runs
  await clock.advance(150)
  expect((await band())[3]).toBe('◓ forums-ugx::x')
  answer({ result: PAGE, text: PAGE })
  await reading
  await clock.settle()
  expect((await band()).slice(3)).toEqual(['▤ Pack-a-Punch camo not showing up on custom gun', 'forums-ugx'])

  // Claude answered: the band is gone
  await $.turn.complete({ turnId: 't1', answer: '', durationMs: 1, isAborted: false, reason: 'answer' } as never)
  await clock.settle()
  expect(await band()).toEqual(['engine'])
})

test('with the BO3 look off, tips say where to turn it on: /config, /plugin, /theme; with it on, how to turn it off', async () => {
  const off = tipsFor(false)
  const about = (tips: readonly string[], route: string) => tips.filter(tip => tip.includes(route) && /BO3 look|Black Ops III/.test(tip))
  expect(about(off, '/config').length).toBeGreaterThanOrEqual(3)
  expect(about(off, '/plugin configure t7kb@t7-reapy')).toHaveLength(1)
  expect(about(off, '/theme')).toHaveLength(1)
  expect(off.filter(tip => tip.includes('BO3 look off'))).toEqual([])

  const on = tipsFor(true)
  expect(on.filter(tip => tip.includes('turn on the BO3 look') || tip.includes('the BO3 look sets'))).toEqual([])
  expect(on.filter(tip => tip.includes('turn the BO3 look off'))).toHaveLength(1)
  expect(about(on, '/plugin configure t7kb@t7-reapy')).toHaveLength(1)
  expect(about(on, '/theme')).toHaveLength(1)
})

test('the line under the prompt moves to its next tip every half minute', async ($, on) => {
  const clock = mock.clock(on, { now: NOW })
  mock.env(on, { LOCALAPPDATA: 'C:\Users\me\AppData\Local' })
  on('process.run', () => ran('t7kb version 4.3.0\n'))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('tool.list', () => ({ value: [] }))
  const tip = async () => {
    const ui = await $.ui.mount({ plugin: MOD, surface: 'terminal', component: 'StatusLine', props: SITES.StatusLine } as never)
    const text = (await ui.find({ type: 'Text', text: /tip: / }))?.text
    await ui.unmount()
    return text
  }
  await $.session.start({ cwd: 'd:/bo3', surface: 'terminal', isInteractive: true })
  await clock.settle()
  const first = await tip()
  await clock.advance(29_000)
  expect(await tip()).toBe(first)
  await clock.advance(1_000)
  expect(await tip()).not.toBe(first)
})

test('the apps show the tip above the prompt, as they have no line under it; the terminal keeps it under', async ($, on) => {
  mock.clock(on, { now: NOW })
  on('ui.render', ($, e) => $.ui.resolve(e).Text({ children: 'engine' }))
  const above = async (surface: 'terminal' | 'desktop') => {
    const ui = await $.ui.mount({ ...ABOVE, surface })
    const tip = await ui.find({ type: 'Text', text: /tip: / })
    await ui.unmount()
    return tip
  }
  expect((await above('desktop'))?.text).toMatch(/^◢ T7 Companion {2}tip: \S/)
  expect(await above('terminal')).toBeFalsy()
})
