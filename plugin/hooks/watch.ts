/**
 * The t7kb tools that work on the game, its builds or Radiant, under any
 * server name (see BUILD_TOOL): once the agent calls one, the session hears
 * what `t7kb watch` says.
 */
export const GAME_TOOL = /^mcp__.*t7kb.*__(build|game_log|radiant_open|map_bounds|map_check|map_command|map_edit|map_find|map_navmesh|map_view)$/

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
