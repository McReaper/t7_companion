/**
 * The t7kb tools that work on the game, its builds or Radiant, under any
 * server name (see BUILD_TOOL): once the agent calls one, the session hears
 * what `t7kb watch` says.
 */
export const GAME_TOOL = /^mcp__.*t7kb.*__(build|game_log|radiant_open|map_command|map_edit|map_find|map_view)$/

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
 * The map whose build `line` says ended, ok or failed, as internal/build's
 * watch words it ("build of zm_mymap failed at link after 3s: ..."); null for
 * any other line.
 */
export function endedBuild(line: string): string | null {
  return /^build of (\S+) (?:finished ok in|failed at) /.exec(line)?.[1] ?? null
}

/**
 * The prompt that starts a turn for lines the last one got after its last
 * request: Claude Code puts them, held, beside it.
 */
export const WAKE = 't7kb watch said more after your last answer: its note is with this message.'

/** What the agent reads for lines the watch said together. */
export function watchMessage(lines: readonly string[]): string {
  return `t7kb watch:\n${lines.join('\n')}`
}
