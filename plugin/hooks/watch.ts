/**
 * The t7kb tools that work on the game, its builds or Radiant, under any
 * server name (see BUILD_TOOL): once the agent calls one, the session hears
 * what `t7kb watch` says.
 */
export const GAME_TOOL = /^mcp__.*t7kb.*__(build|game_command|game_log|game_restart|game_view|radiant_open|map_command|map_edit|map_find|map_navmesh|map_view)$/

/** Claude Code's tools that run a command line. */
export const SHELL_TOOL = /^(Bash|PowerShell)$/

/**
 * Whether `command` runs t7kb on the game, its builds or Radiant: the same work
 * as GAME_TOOL, from the command line. t7kb goes by its name, by a path to it,
 * quoted or not, or by a variable that holds one (`T=…/t7kb.exe; $T build zm_x`).
 */
export function isGameCommand(command: string): boolean {
  return /t7kb/i.test(command) && /(?:t7kb(?:\.exe)?|\$\{?[\w:]+\}?)["']?\s+(?:build|game|map|radiant)\s/i.test(command)
}

/**
 * The plugin's skills on the same work: the agent reads one before asking the
 * person to build from the Launcher or play, with no tool call to tell.
 */
const GAME_SKILLS = new Set(['compiling', 'debugging', 'lighting', 'mapping'])

/** A line of the watch, and what it is about, the closest first (see WATCH_ENV). */
export type Said = { about: string[]; line: string }

/**
 * Has `t7kb watch` say what each line is about: a map or a mod by name, the
 * one Radiant has open or the game runs included, or `build:<target>` for a
 * build t7kb ran. A t7kb that doesn't know the variable writes plain lines.
 */
export const WATCH_ENV = { T7KB_WATCH_ABOUT: '1' }

/** What the watch wrote as one line: a plain one, an error's, is about nothing known. */
export function parseSaid(text: string): Said {
  try {
    const said = JSON.parse(text) as Partial<Said> | null
    if (typeof said?.line === 'string' && Array.isArray(said.about)) {
      return { about: said.about.filter(key => typeof key === 'string'), line: said.line }
    }
  } catch {
    // plain text
  }
  return { about: [], line: text }
}

/** A map or a mod as the watch names it: `map_source/zm/zm_A.map` is `zm_a`. */
function nameOf(target: string): string {
  return (target.split(/[\\/]/).pop() ?? '').replace(/\.map$/i, '').toLowerCase()
}

/** Starting a build of `target` makes its end this session's; any other call, the target alone. */
function claimsOn(target: string, isStart: boolean): string[] {
  const name = nameOf(target)
  if (name === '') return []
  return isStart ? [`build:${name}`, name] : [name]
}

/** What a call of a GAME_TOOL makes this session's: the map or mod it names, and the build it starts. */
export function toolClaims(tool: string, args: Record<string, unknown>): string[] {
  const target = args.name ?? args.map
  if (typeof target !== 'string') return []
  return claimsOn(target, /__build$/.test(tool) && args.status !== true && args.cancel !== true)
}

/**
 * The same for each t7kb command of a command line. What follows its verb is
 * read up to the command's end or a redirection.
 */
export function commandClaims(command: string): string[] {
  const calls = command.matchAll(
    /\s(build|game\s+(?:log|restart)|radiant\s+open|map\s+\w+)(?=\s)((?:"[^"]*"|'[^']*'|(?![\d*]?[<>])[^"';|&\n])*)/g,
  )
  return [...calls].flatMap(([, verb, rest = '']) => {
    const words = (rest.match(/(?:"[^"]*"|'[^']*'|\S)+/g) ?? []).map(word => word.replace(/["']/g, ''))
    const isStart = verb === 'build' && !words.some(word => word === '--status' || word === '--cancel')
    return targetsOf(words).flatMap(target => claimsOn(target, isStart))
  })
}

/**
 * The word that names the target: the first that isn't an option's value. With
 * none, `--wait zm_a` or `--map zm_a`, each word an option comes before: one
 * that is its value names no map, so it claims nothing a line is about.
 */
function targetsOf(words: readonly string[]): string[] {
  const target = words.find((word, i) => !word.startsWith('-') && !/^--?[\w-]+$/.test(words[i - 1] ?? ''))
  return target === undefined ? words.filter(word => !word.startsWith('-')) : [target]
}

/** The map or mod whose folder holds the file at `path`; null for any other file. */
export function ownerOfFile(path: string): string | null {
  const name = nameOf(/[\\/](?:usermaps|mods)[\\/]([^\\/]+)[\\/]/i.exec(path)?.[1] ?? '')
  return name === '' ? null : name
}

/** The map a Radiant tool answered for, the one open there; null for any other answer. */
export function answeredMap(answer: string | null): string | null {
  const name = nameOf(/"map":\s*"([^"]+)"/.exec(answer ?? '')?.[1] ?? '')
  return name === '' ? null : name
}

// The sessions that watch, as the plugin's store keeps them, the last to work
// last: `<id>` for its work on the game, `<id> <key>` for its work on what a
// line can be about. An earlier version of the plugin, in a session not
// reloaded since, reads the last `<id>` alone.

/** The session an entry of the list is of. */
export function sessionOf(entry: string): string {
  return entry.split(' ', 1)[0] ?? ''
}

/** The list once session `id` has worked on `keys`. */
export function withClaims(entries: readonly string[], id: string, keys: readonly string[]): string[] {
  const mine = [...keys.map(key => `${id} ${key}`), id]
  return [...entries.filter(entry => !mine.includes(entry)), ...mine]
}

/** The session that worked last on `key`; undefined for none. */
export function claimantOf(entries: readonly string[], key: string): string | undefined {
  const claim = entries.findLast(entry => entry === `${sessionOf(entry)} ${key}`)
  return claim === undefined ? undefined : sessionOf(claim)
}

/**
 * The list once session `id`'s call that claimed `keys` was refused: it started
 * no build. Give it the keys the call won alone: a build that was the session's
 * already runs on.
 */
export function withoutStart(entries: readonly string[], id: string, keys: readonly string[]): string[] {
  const started = keys.filter(key => key.startsWith('build:')).map(key => `${id} ${key}`)
  return entries.filter(entry => !started.includes(entry))
}

/**
 * The session a line about `about` is for: the last to work on the closest
 * thing any worked on, else the last to work on the game; undefined for none.
 */
export function hearerOf(entries: readonly string[], about: readonly string[]): string | undefined {
  for (const key of about) {
    const id = claimantOf(entries, key)
    if (id !== undefined) return id
  }
  return entries.findLast(entry => !entry.includes(' '))
}

/** Whether `skill`, as `skill.prompt` names it, is one of GAME_SKILLS of this plugin. */
export function isGameSkill(skill: string, pluginName: string | undefined): boolean {
  const [plugin, name] = skill.includes(':') ? skill.split(':', 2) : [pluginName, skill]
  return plugin === 't7kb' && name !== undefined && GAME_SKILLS.has(name)
}

/**
 * The whole lines of what the watch wrote so far: `rest` is the end of a line
 * still being written, kept for the next piece.
 */
export function splitLines(rest: string, text: string): { lines: string[]; rest: string } {
  const parts = (rest + text).split(/\r?\n/)
  const last = parts.pop() ?? ''
  return { lines: parts.filter(line => line.trim() !== ''), rest: last }
}

/**
 * The map whose build `line` says ended, ok, failed or cancelled, as internal/build's
 * watch words it ("build of zm_mymap failed at link after 3s: ..."); null for
 * any other line.
 */
export function endedBuild(line: string): string | null {
  return /^build of (\S+) (?:finished ok in|failed at|cancelled at) /.exec(line)?.[1] ?? null
}

/**
 * Whether `line` says a stage of a build starts, as internal/build's watch
 * words it ("zm_mymap: light started (medium; 74 s last time)"): the bar and
 * the panel show the person the stage, and the agent has nothing to do then.
 */
export function isStageStart(line: string): boolean {
  return /^\S+: (?:gdt|compile|light|link|run) started(?: \(.*\))?$/.test(line)
}

/**
 * The prompt that starts a turn for lines the last one got after its last
 * request: Claude Code puts them, held, beside it.
 */
export const WAKE = 't7kb watch said more after your last answer: its note is with this message.'

/** Claude Code's tools that write a file as text. */
export const TEXT_EDIT_TOOL = /^(Edit|MultiEdit|Write)$/

/**
 * What the agent reads after it edited a Radiant map as text: the way through
 * Radiant, and where to take an edit map_edit can't make. Null for any other file.
 */
export function mapEditAdvice(path: string): string | null {
  if (!/\.map$/i.test(path)) return null
  const name = path.split(/[\\/]/).pop() ?? path
  return (
    `${name} was edited as text. A Radiant that has this map open doesn't see the edit, and its next save ` +
    'writes over it. t7kb:map_edit makes the edit through the running Radiant instead (t7kb:mapping says how; ' +
    't7kb:radiant_open opens the map). If map_edit cannot express this edit, tell the person, and offer to ' +
    'send the missing case upstream with t7kb:contribute.'
  )
}

/**
 * What the agent reads after it edited a GDT as text: the gdt_* tools, which
 * hold an edit to the install's own rules, and where to take an edit gdt_edit
 * can't make. Null for any other file.
 */
export function gdtEditAdvice(path: string): string | null {
  if (!/\.gdt$/i.test(path)) return null
  const name = path.split(/[\\/]/).pop() ?? path
  return (
    `${name} was edited as text. t7kb:gdt_edit makes such an edit against the install's own rules: each ` +
    "field checked against the deffiles and a material's techset, paths escaped, and a dry run first " +
    '(t7kb:assets says how). Run t7kb:gdt_check on this GDT now for what a text edit can break unseen: a ' +
    "reference to an asset in no GDT, a missing source file, a field APE doesn't declare. An APE that has " +
    'this GDT open writes over the edit at its next save. If gdt_edit cannot express this edit, tell the ' +
    'person, and offer to send the missing case upstream with t7kb:contribute.'
  )
}

/** What the agent reads for lines the watch said together. */
export function watchMessage(lines: readonly string[]): string {
  return `t7kb watch:\n${lines.join('\n')}`
}
