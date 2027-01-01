import { buildCard, gdtCard, parseHits, parseRead, textOf } from './cards'
import { gdtEditCard, gdtFindCard, gdtGetCard, gdtRefsCard, gdtSchemaCard } from './gdt-cards'

// What each t7kb call did, as one line: the band above the prompt lists a
// turn's calls this way while Claude works, and the transcript keeps one line
// summing up each run of calls. Every state reads by its mark's shape.

/** Any tool of t7kb's MCP server, under the plugin's name or a hand-registered one. */
export const T7KB_TOOL = /^mcp__.*t7kb.*__([a-z_]+)$/

/**
 * Every tool of t7kb's MCP server, and how the band sums up a call of it:
 * `summary`, a line of its own in `doneLine` (what it found); `generic`, the
 * tool's name and what it was about. internal/cli/toolsets_test.go holds this
 * list to the server's tools, as it does check_skills.py's: a tool added there
 * and not here fails CI.
 */
export const TOOL_LINES = {
  ai_check: 'generic',
  ai_get: 'generic',
  build: 'summary',
  create: 'generic',
  game_command: 'generic',
  game_log: 'generic',
  game_restart: 'generic',
  game_view: 'generic',
  gdt_check: 'summary',
  gdt_edit: 'summary',
  gdt_find: 'summary',
  gdt_get: 'summary',
  gdt_refs: 'summary',
  gdt_schema: 'summary',
  get: 'summary',
  map_navmesh: 'generic',
  map_command: 'generic',
  map_edit: 'generic',
  map_find: 'generic',
  map_view: 'generic',
  radiant_open: 'generic',
  search: 'summary',
  shader_decompile: 'generic',
  zone_check: 'generic',
  zone_contents: 'generic',
  zone_explain: 'generic',
} as const satisfies Record<string, 'summary' | 'generic'>

/** One call as the band lists it: its mark, what it was about, what it found. */
/** A line of a call's detail, which the panel unfolds under it. */
export type DetailRow = { mark: string; text: string; right?: string }

export type ActivityLine = {
  id: string
  tool: string
  mark: string
  text: string
  right: string
  isRunning: boolean
  /** What the call found, row by row, for the panel; none while it runs. */
  detail?: DetailRow[]
}

/** The turning mark of a call still running: its shape moves, not its color. */
export const SPIN = ['◐', '◓', '◑', '◒'] as const

const short = (s: string, n = 60) => (s.length > n ? `${s.slice(0, n - 1)}…` : s)
const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

/** The tool's own name: `search` for `mcp__plugin_t7kb_t7kb__search`. */
export function toolName(tool: string): string {
  return T7KB_TOOL.exec(tool)?.[1] ?? tool
}

/** What a call is about, from its input: a query, a document, an asset, a map. */
export function subjectOf(name: string, input: unknown): string {
  const args = (typeof input === 'object' && input !== null ? input : {}) as Record<string, unknown>
  const first = ['query', 'doc_id', 'name', 'asset', 'file', 'map', 'zone', 'path', 'command']
    .map(key => args[key])
    .find(value => typeof value === 'string' && value !== '')
  return typeof first === 'string' ? first : name
}

/** The line of a call still running. */
export function runningLine(id: string, tool: string, input: unknown): ActivityLine {
  const name = toolName(tool)
  const doing = name === 'search' ? 'searching…' : name === 'get' ? 'reading…' : name === 'build' ? 'building…' : `${name}…`
  return { id, tool: name, mark: SPIN[0], text: short(subjectOf(name, input)), right: doing, isRunning: true }
}

/** The line of a call that ended: its mark and what it found. */
export function doneLine(id: string, tool: string, input: unknown, isError: boolean, output: unknown): ActivityLine {
  const line = summaryLine(id, tool, input, isError, output)
  const text = textOf(output)
  return { ...line, detail: text === null ? [] : detailOf(line.tool, text, isError) }
}

function summaryLine(id: string, tool: string, input: unknown, isError: boolean, output: unknown): ActivityLine {
  const name = toolName(tool)
  const subject = short(subjectOf(name, input))
  const base = { id, tool: name, isRunning: false }
  if (isError) return { ...base, mark: '✗', text: subject, right: `${name} failed` }
  const text = textOf(output)
  if (text === null) return { ...base, mark: '✓', text: subject, right: name }
  switch (name) {
    case 'search': {
      const hits = parseHits(text) ?? []
      return { ...base, mark: '⌕', text: subject, right: plural(hits.length, 'hit') }
    }
    case 'get': {
      const page = parseRead(text)
      return { ...base, mark: '▤', text: short(page?.title ?? subject), right: page?.source ?? '' }
    }
    case 'build': {
      const card = buildCard(text)
      return { ...base, mark: card === null ? '●' : (card.foot?.slice(0, 1) ?? '✓'), text: subject, right: card?.foot ?? 'started' }
    }
    case 'gdt_check':
    case 'gdt_get': {
      const card = name === 'gdt_check' ? gdtCard(text) : gdtGetCard(text)
      const marks = card?.rows.map(row => row.mark) ?? []
      const errors = marks.filter(m => m === '✗').length
      const warnings = name === 'gdt_check' ? Number(/(\d+) warning/.exec(card?.foot ?? '')?.[1] ?? 0) : marks.filter(m => m === '▲').length
      const allErrors = name === 'gdt_check' ? Number(/(\d+) error/.exec(card?.foot ?? '')?.[1] ?? 0) : errors
      return { ...base, mark: allErrors > 0 ? '✗' : warnings > 0 ? '▲' : '✓', text: `${name} ${subject}`, right: issueCount(allErrors, warnings) }
    }
    case 'gdt_find': {
      const rows = gdtFindCard(text)?.rows ?? []
      const none = rows[0]?.mark === '✗'
      return { ...base, mark: none ? '✗' : '◆', text: `gdt_find ${subject}`, right: none ? 'in no GDT' : plural(rows.length, 'GDT') }
    }
    case 'gdt_refs': {
      const head = gdtRefsCard(text)?.rows[0]?.text ?? ''
      return { ...base, mark: '◆', text: `gdt_refs ${subject}`, right: /\d+ assets?/.exec(head)?.[0] ?? 'none' }
    }
    case 'gdt_schema': {
      const heads = (gdtSchemaCard(text)?.rows ?? []).filter(row => row.mark === '◆').map(row => row.text)
      return { ...base, mark: '◆', text: `gdt_schema ${subject}`, right: heads.join(' · ') }
    }
    case 'gdt_edit': {
      const card = gdtEditCard(text)
      const count = (mark: string) => card?.rows.filter(row => row.mark === mark).length ?? 0
      const changes = [`~${count('~')}`, `+${count('+')}`, `−${count('−')}`].join(' ')
      const state = card?.foot?.startsWith('✓') ? 'saved' : card?.foot?.startsWith('✗') ? 'refused' : 'dry run'
      return { ...base, mark: state === 'refused' ? '✗' : state === 'saved' ? '✓' : '○', text: `gdt_edit ${subject}`, right: `${changes} · ${state}` }
    }
    default:
      return { ...base, mark: '✓', text: `${name} ${subject === name ? '' : subject}`.trim(), right: '' }
  }
}

/** Reliability as five cells, solid for each fifth: it reads without color. */
export function reliabilityBar(r: number): string {
  if (Number.isNaN(r)) return ''
  const full = Math.max(0, Math.min(5, Math.round(r * 5)))
  return '▰'.repeat(full) + '▱'.repeat(5 - full)
}

const DETAIL_ROWS = 12

/** What a call found, row by row: the panel unfolds it under the call's line. */
export function detailOf(name: string, text: string, isError: boolean): DetailRow[] {
  if (isError) return firstLines(text)
  switch (name) {
    case 'search': {
      const hits = parseHits(text) ?? []
      return hits.slice(0, DETAIL_ROWS).map(h => ({
        mark: h.isCode ? '◇' : '·',
        text: h.title,
        right: `${h.source} ${reliabilityBar(h.reliability)}`.trim(),
      }))
    }
    case 'get': {
      const page = parseRead(text)
      if (page === null) return firstLines(text)
      const docId = /^doc_id: (.+)$/m.exec(text)?.[1] ?? ''
      const url = /^url: (.+)$/m.exec(text)?.[1]
      const rows: DetailRow[] = [
        { mark: '·', text: docId, right: `${page.source} ${reliabilityBar(page.reliability)}`.trim() },
      ]
      if (url !== undefined) rows.push({ mark: '·', text: url })
      if (page.of !== null) {
        const size = page.to - page.from
        rows.push({ mark: '·', text: `page ${Math.floor(page.from / size) + 1} of ${Math.ceil(page.of / size)}`, right: `${page.of} chars` })
      }
      return rows
    }
    default: {
      const card =
        name === 'build' ? buildCard(text)
        : name === 'gdt_check' ? gdtCard(text, DETAIL_ROWS)
        : name === 'gdt_get' ? gdtGetCard(text)
        : name === 'gdt_find' ? gdtFindCard(text)
        : name === 'gdt_refs' ? gdtRefsCard(text)
        : name === 'gdt_schema' ? gdtSchemaCard(text)
        : name === 'gdt_edit' ? gdtEditCard(text)
        : null
      if (card === null) return firstLines(text)
      const rows = card.rows.slice(0, DETAIL_ROWS).map(row => ({
        mark: row.mark,
        text: row.aside === undefined || row.aside === '' ? row.text : `${row.text}  ${row.aside}`,
        right: row.right,
      }))
      const more = card.rows.length - rows.length
      return [
        ...rows,
        ...(more > 0 ? [{ mark: '·', text: `… ${more} more (ctrl+o in the transcript)` }] : []),
        ...(card.foot === undefined ? [] : [{ mark: '·', text: card.foot }]),
      ]
    }
  }
}

/** A tool with no reading of its own: its answer's first lines. */
function firstLines(text: string): DetailRow[] {
  return text
    .split(/\r?\n/)
    .map(line => line.trim())
    .filter(line => line !== '')
    .slice(0, 6)
    .map(line => ({ mark: '·', text: short(line, 120) }))
}

function issueCount(errors: number, warnings: number): string {
  if (errors === 0 && warnings === 0) return 'no issue'
  return [errors > 0 ? `✗${errors}` : '', warnings > 0 ? `▲${warnings}` : ''].filter(s => s !== '').join(' ')
}

/** One line summing up a run of calls: `t7kb · 2 searches · 6 docs read · gdt_get ▲40`. */
export function summaryOf(lines: readonly ActivityLine[]): string | null {
  const done = lines.filter(line => !line.isRunning)
  if (done.length === 0) return null
  const searches = done.filter(line => line.tool === 'search').length
  const reads = done.filter(line => line.tool === 'get').length
  const parts = [
    searches === 0 ? '' : `${searches} search${searches === 1 ? '' : 'es'}`,
    reads === 0 ? '' : `${plural(reads, 'doc')} read`,
    ...done.filter(line => line.tool !== 'search' && line.tool !== 'get').map(line => `${line.tool}${line.right === '' ? '' : ` ${line.right}`}`),
  ].filter(s => s !== '')
  return `t7kb · ${parts.join(' · ')}`
}
