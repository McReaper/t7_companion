import { atom, read } from 'claude-code'
import type { EngineInterface, On } from 'claude-code'

import { clock, liveSeconds } from './build'
import { gdtEditCard, gdtFindCard, gdtGetCard, gdtRefsCard, gdtSchemaCard } from './gdt-cards'
import { TERMINAL_ORANGE } from './look'

// Cards in place of t7kb tools' raw results, and the T7 Companion panel.
// Every state reads by its shape: ✓ done, ✗ failed, ▲ warning, ● running,
// ○ to come.

/** A t7kb tool under the plugin's server or a hand-registered one. */
export const CARD_TOOL = /^mcp__.*t7kb.*__(build|gdt_check|gdt_get|gdt_find|gdt_refs|gdt_schema|gdt_edit|search|get)$/
/** The knowledge base's tools, drawn together as one live card. */
const KB_TOOL = /^mcp__.*t7kb.*__(search|get)$/

/** The text of a tool's output, as an MCP tool's result carries it. */
export function textOf(output: unknown): string | null {
  if (typeof output === 'string') return output
  const blocks = Array.isArray(output)
    ? output
    : typeof output === 'object' && output !== null && Array.isArray((output as { content?: unknown }).content)
      ? (output as { content: unknown[] }).content
      : null
  if (blocks === null) return null
  const texts = blocks.flatMap(block =>
    typeof block === 'object' && block !== null && typeof (block as { text?: unknown }).text === 'string'
      ? [(block as { text: string }).text]
      : [],
  )
  return texts.length === 0 ? null : texts.join('\n')
}

function parseJson(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

/** One line of a card: its mark, its words, and dim words after them. */
export type CardRow = {
  /** The row's mark, a shape: ✓ ✗ ▲ ● ○ ⌕ ▤ ◆ ▣ + ~ −, a turning ◐◓◑◒, or · for none. */
  mark: string
  text: string
  /** Dim words right after the text. */
  aside?: string
  /** Dim words at the card's right edge, lined up from row to row. */
  right?: string
  /** A heading row, in bold; a row a step down, dim. */
  isHead?: boolean
  isDim?: boolean
}
/** A card: its title, its rows, and a line under them. */
export type Card = { title: string; rows: CardRow[]; foot?: string; legend?: string }

type Stage = { name?: unknown; ok?: unknown; seconds?: unknown; note?: unknown; errors?: unknown }

/** A build's report, from `build`'s answer (`wait`) or its state (`status`). */
export function buildCard(text: string): Card | null {
  const got = parseJson(text) as { report?: unknown; target?: unknown } | null
  if (got === null || typeof got !== 'object') return null
  const report = (typeof got.report === 'object' && got.report !== null ? got.report : got) as {
    target?: unknown
    kind?: unknown
    ok?: unknown
    stages?: unknown
  }
  if (!Array.isArray(report.stages)) return null
  const stages = report.stages as Stage[]
  const rows: CardRow[] = stages.map(s => {
    const errors = Array.isArray(s.errors) ? s.errors.length : 0
    const seconds = typeof s.seconds === 'number' ? clock(s.seconds) : ''
    const note = errors > 0 ? `${errors} error${errors === 1 ? '' : 's'}` : typeof s.note === 'string' ? s.note : ''
    return { mark: s.ok === true ? '✓' : '✗', text: `${String(s.name ?? '?').padEnd(8)} ${seconds.padStart(5)}`, aside: note }
  })
  const total = stages.reduce((sum, s) => sum + (typeof s.seconds === 'number' ? s.seconds : 0), 0)
  const target = String(report.target ?? got.target ?? 'build')
  const kind = typeof report.kind === 'string' ? ` · ${report.kind}` : ''
  return {
    title: `build ${target}${kind}`,
    rows,
    foot: report.ok === true ? `✓ built in ${clock(total)}` : `✗ failed after ${clock(total)}`,
  }
}

type GdtIssue = { level?: unknown; field?: unknown; message?: unknown }
type GdtAsset = { asset?: unknown; type?: unknown; issues?: unknown }

/** `gdt_check`'s verdict: the counts, then each issue, worst first. */
export function gdtCard(text: string, room = 6): Card | null {
  const got = parseJson(text) as {
    file?: unknown
    assets_checked?: unknown
    errors?: unknown
    warnings?: unknown
    assets_with_issues?: unknown
  } | null
  if (got === null || typeof got !== 'object' || typeof got.assets_checked !== 'number') return null
  const issues: CardRow[] = []
  for (const a of (Array.isArray(got.assets_with_issues) ? got.assets_with_issues : []) as GdtAsset[]) {
    for (const i of (Array.isArray(a.issues) ? a.issues : []) as GdtIssue[]) {
      issues.push({
        mark: i.level === 'error' ? '✗' : '▲',
        text: `${String(a.asset)}${typeof i.field === 'string' ? `.${i.field}` : ''}`,
        aside: String(i.message ?? ''),
      })
    }
  }
  issues.sort((x, y) => (x.mark === y.mark ? 0 : x.mark === '✗' ? -1 : 1))
  const errors = Number(got.errors ?? 0)
  const warnings = Number(got.warnings ?? 0)
  const shown = issues.slice(0, room)
  return {
    title: `gdt ${String(got.file ?? '')}`,
    rows: shown.length > 0 ? shown : [{ mark: '✓', text: 'no issue' }],
    foot: `${got.assets_checked} assets · ${errors} error${errors === 1 ? '' : 's'} · ${warnings} warning${
      warnings === 1 ? '' : 's'
    }${issues.length > shown.length ? ` · ${issues.length - shown.length} more (ctrl+o)` : ''}`,
  }
}

/** One search hit: where it ranks, its title, source and reliability. */
export type Hit = { rank: number; title: string; source: string; reliability: number; isCode: boolean }

/** `search`'s hits, as its MCP answer lists them; null for no list. */
export function parseHits(text: string): Hit[] | null {
  const lines = text.split(/\r?\n/)
  const hits: Hit[] = []
  let parts = 0
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i] ?? ''
    const hit = /^\s*(\d+)\.\s+(\S+)\s+\((?:source:\s*)?([^,)]+)(?:,\s*reliability:\s*([\d.]+))?\)/.exec(line)
    if (hit) {
      hits.push({
        rank: Number(hit[1]),
        title: (lines[i + 1] ?? '').trim() || (hit[2] ?? ''),
        source: (hit[3] ?? '').trim(),
        reliability: hit[4] === undefined ? Number.NaN : Number(hit[4]),
        isCode: parts > 1,
      })
    } else if (/^\S/.test(line)) {
      parts++ // a part's heading: the guides, then the code and data files
    }
  }
  if (hits.length === 0) return text.trim() === 'No results.' ? [] : null
  if (parts <= 1) for (const h of hits) h.isCode = false
  return hits
}

/** What a `get` page shows: the document, and which part of it. */
export type Read = { title: string; source: string; reliability: number; from: number; to: number; of: number | null }

export function parseRead(text: string): Read | null {
  const title = /^# (.+)$/m.exec(text)?.[1]
  if (title === undefined) return null
  const src = /^source: (\S+)\s+·\s+reliability: ([\d.]+)$/m.exec(text)
  const cut = /\[truncated: characters (\d+)–(\d+) of (\d+) shown/.exec(text)
  return {
    title,
    source: src?.[1] ?? '',
    reliability: src?.[2] === undefined ? Number.NaN : Number(src[2]),
    from: cut ? Number(cut[1]) : 0,
    to: cut ? Number(cut[2]) : 0,
    of: cut ? Number(cut[3]) : null,
  }
}

/** One knowledge-base call, running or done, as the card draws it. */
export type KbEntry =
  | { kind: 'search'; query: string; isRunning: boolean; hits: Hit[] | null }
  | { kind: 'get'; docId: string; find: string | null; isRunning: boolean; read: Read | null }

export function kbEntry(tool: string, input: unknown, isRunning: boolean, output: unknown): KbEntry | null {
  const args = (typeof input === 'object' && input !== null ? input : {}) as Record<string, unknown>
  const text = isRunning ? null : textOf(output)
  if (tool.endsWith('__search')) {
    return { kind: 'search', query: String(args.query ?? ''), isRunning, hits: text === null ? null : parseHits(text) }
  }
  if (tool.endsWith('__get')) {
    return {
      kind: 'get',
      docId: String(args.doc_id ?? ''),
      find: typeof args.find === 'string' ? args.find : null,
      isRunning,
      read: text === null ? null : parseRead(text),
    }
  }
  return null
}

/** Reliability as five cells, solid for each fifth: it reads without color. */
export function reliabilityBar(r: number): string {
  if (Number.isNaN(r)) return '     '
  const full = Math.max(0, Math.min(5, Math.round(r * 5)))
  return '▰'.repeat(full) + '▱'.repeat(5 - full)
}

/** How much of a document a page showed, as twelve cells. */
export function readBar(read: Read, cells = 12): string {
  if (read.of === null || read.of === 0) return '█'.repeat(cells)
  const start = Math.floor((read.from / read.of) * cells)
  const end = Math.max(start + 1, Math.ceil((read.to / read.of) * cells))
  return '░'.repeat(start) + '█'.repeat(end - start) + '░'.repeat(Math.max(0, cells - end))
}

/** The search hits a card lists: the best guides, then the best code file. */
export function shownHits(hits: Hit[]): Hit[] {
  return [...hits.filter(h => !h.isCode).slice(0, 3), ...hits.filter(h => h.isCode).slice(0, 1)]
}

/** The turning mark of a call still running: its shape moves, not its color. */
const SPIN = ['◐', '◓', '◑', '◒'] as const

/** How a page read sits in its document: `page 2 of 3`; null when whole. */
export function pageOf(r: Read): string | null {
  if (r.of === null || r.to <= r.from) return null
  const size = r.to - r.from
  return `page ${Math.floor(r.from / size) + 1} of ${Math.ceil(r.of / size)}`
}

/** What the reliability cells mean, under a card that shows them. */
export const RELIABILITY_LEGEND = '▰ reliability: stock files ▰▰▰▰▰ · forums ▰▰▰▱▱ · Discord ▰▱▱▱▱'

/** The knowledge base's calls, in the order they ran. */
export function kbRows(entries: KbEntry[], turn: number): CardRow[] {
  const turning = SPIN[turn % SPIN.length] ?? '◐'
  // sources padded to one width, so the reliability cells line up
  const sources = entries.flatMap(entry =>
    entry.kind === 'search' ? shownHits(entry.hits ?? []).map(h => h.source) : entry.read === null ? [] : [entry.read.source],
  )
  const width = Math.max(0, ...sources.map(s => s.length))
  const trust = (source: string, r: number) => `${source.padEnd(width)}  ${reliabilityBar(r)}`
  return entries.flatMap((entry): CardRow[] => {
    if (entry.kind === 'search') {
      if (entry.isRunning) return [{ mark: turning, text: entry.query, right: 'searching…', isHead: true }]
      const hits = entry.hits ?? []
      const shown = shownHits(hits)
      return [
        { mark: '⌕', text: entry.query, right: `${hits.length} hit${hits.length === 1 ? '' : 's'}`, isHead: true },
        ...shown.map((h): CardRow => ({ mark: '·', text: h.title, right: trust(h.source, h.reliability) })),
        ...(hits.length > shown.length ? [{ mark: '·', text: `… ${hits.length - shown.length} more`, isDim: true } as CardRow] : []),
      ]
    }
    const where = entry.find === null ? '' : `  at "${entry.find}"`
    if (entry.isRunning || entry.read === null) {
      return [{ mark: entry.isRunning ? turning : '▤', text: `${entry.docId}${where}`, right: entry.isRunning ? 'reading…' : '' }]
    }
    const r = entry.read
    const page = pageOf(r)
    return [{ mark: '▤', text: r.title, aside: `${page === null ? '' : page}${where}`.trim(), right: trust(r.source, r.reliability) }]
  })
}

export function cardOf(tool: string, text: string): Card | null {
  if (tool.endsWith('__build')) return buildCard(text)
  if (tool.endsWith('__gdt_check')) return gdtCard(text)
  if (tool.endsWith('__gdt_get')) return gdtGetCard(text)
  if (tool.endsWith('__gdt_find')) return gdtFindCard(text)
  if (tool.endsWith('__gdt_refs')) return gdtRefsCard(text)
  if (tool.endsWith('__gdt_schema')) return gdtSchemaCard(text)
  if (tool.endsWith('__gdt_edit')) return gdtEditCard(text)
  return null
}

// ---- the panel ----

export const PANEL = 't7kb-panel'

// The values the panel reads, as register.tsx keeps them (the same keys and
// shape tags as there).
const followed = atom({ plugin: 't7kb', key: 'build' } as const, null, { shape: 'build-2' })
const tick = atom({ plugin: 't7kb', key: 'tick' } as const, 0)
const heardLog = atom({ plugin: 't7kb', key: 'heard' } as const, [])
const lookups = atom({ plugin: 't7kb', key: 'lookups' } as const, [])
// Turns while a knowledge-base call runs: the cards' running marks redraw.
const spin = atom({ plugin: 't7kb', key: 'spin' } as const, 0)

const STAGE_MARK = { done: '✓', failed: '✗', running: '●', planned: '○' } as const

/** Hooks the cards, the panel and its command. */
export function cards(on: On): void {
  // A t7kb call's own row: the row, then its card, live while it runs; ctrl+o
  // shows the row as Claude Code draws it.
  on('ui.render', { component: 'ToolUse' }, async ($, e, next) => {
    if (!CARD_TOOL.test(e.props.tool) || e.props.isExpanded === true || e.props.isErrored) return next(e)
    const found = await cardsOf($, [e.props])
    if (found === null) return next(e)
    const row = await next(e)
    return cardColumn($.ui.resolve(e), row, found)
  })
  // ...whose raw result the card stands for.
  on('ui.render', { component: 'ToolResult' }, ($, e, next) => {
    if (!CARD_TOOL.test(e.props.tool) || e.props.isExpanded === true || e.props.isErrored) return next(e)
    const text = textOf(e.props.output)
    const isCarded = text !== null && (KB_TOOL.test(e.props.tool) || cardOf(e.props.tool, text) !== null)
    return isCarded ? $.ui.resolve(e).Box({}) : next(e)
  })

  // A run of calls folded into one line (`Called plugin:t7kb:t7kb`), which
  // draws no result: its t7kb calls' cards under the line, live too.
  on('ui.render', { component: 'ToolGroup' }, async ($, e, next) => {
    if (e.props.isExpanded) return next(e)
    const found = await cardsOf($, e.props.calls.filter(call => !call.isErrored))
    if (found === null) return next(e)
    const line = await next(e)
    return cardColumn($.ui.resolve(e), line, found)
  })

  on('command.run', { command: 'panel' }, async $ => {
    await $.ui.open({ id: PANEL, title: 'T7 Companion' })
    return { text: 'T7 Companion panel opened.' }
  })

  on('ui.render', { component: 'Pane', requestId: PANEL }, async ($, e) => {
    const { Box, Text } = $.ui.resolve(e)
    const b = await read($, followed)
    await read($, tick)
    const now = await $.clock.now()
    const heard = await read($, heardLog)
    const found = await read($, lookups)
    const head = (title: string) => (
      <Text color={TERMINAL_ORANGE} bold>
        {`◢ ${title}`}
      </Text>
    )
    return (
      <Box flexDirection="column" gap={1}>
        <Box flexDirection="column">
          {head('Build')}
          {b === null ? (
            <Text dimColor>No build yet.</Text>
          ) : (
            <>
              <Text bold>{`${b.target}${b.isDone ? (b.isOk ? '  ✓ built' : '  ✗ failed') : b.isLost ? '  ✗ lost' : ''}`}</Text>
              {b.stages.map(s => (
                <Text dimColor={s.state === 'planned'}>
                  {`${STAGE_MARK[s.state]} ${s.name.padEnd(8)} ${s.state === 'planned' ? '' : clock(liveSeconds(s, b, now))}${
                    s.errors > 0 ? `  ${s.errors} errors` : ''
                  }`}
                </Text>
              ))}
            </>
          )}
        </Box>
        <Box flexDirection="column">
          {head('Watch')}
          {heard.length === 0 ? <Text dimColor>Nothing heard.</Text> : heard.slice(-8).map(line => <Text wrap="truncate-end">{line}</Text>)}
        </Box>
        <Box flexDirection="column">
          {head('Knowledge base')}
          {found.length === 0 ? (
            <Text dimColor>No search yet.</Text>
          ) : (
            found.slice(-6).map(f => (
              <Text wrap="truncate-end">
                {`○ ${f.query}`}
                <Text dimColor>{f.top === null ? '' : `  → ${f.top}`}</Text>
              </Text>
            ))
          )}
        </Box>
      </Box>
    )
  })
}

type Drawn = Pick<ReturnType<EngineInterface['ui']['resolve']>, 'Box' | 'Text'>

/** A card in an orange frame: its title, a row a line, its foot. */
function cardNode({ Box, Text }: Drawn, card: Card) {
  return (
    <Box flexDirection="column" borderStyle="single" borderColor={TERMINAL_ORANGE} paddingX={1}>
      <Text color={TERMINAL_ORANGE} bold>
        {card.title}
      </Text>
      {card.rows.map(row => (
        <Box>
          <Box flexGrow={1} flexShrink={1}>
            <Text wrap="truncate-end" bold={row.isHead === true} dimColor={row.isDim === true}>
              {row.mark === '·' ? `  ${row.text}` : `${row.mark} ${row.text}`}
              {row.aside !== undefined && row.aside !== '' && <Text dimColor>{`  ${row.aside}`}</Text>}
            </Text>
          </Box>
          {row.right !== undefined && row.right !== '' && (
            <Box flexShrink={0} marginLeft={2}>
              <Text dimColor>{row.right}</Text>
            </Box>
          )}
        </Box>
      ))}
      {card.foot !== undefined && <Text bold>{card.foot}</Text>}
      {card.legend !== undefined && <Text dimColor>{card.legend}</Text>}
    </Box>
  )
}

/** A row, then its cards under it. */
function cardColumn(els: Drawn, row: unknown, found: Card[]) {
  const { Box } = els
  return (
    <Box flexDirection="column">
      {row as never}
      {found.map(card => cardNode(els, card))}
    </Box>
  )
}

// The cards of some calls: one live card for the knowledge base's, one for
// each other's result; null for none.
async function cardsOf(
  $: EngineInterface,
  calls: readonly { tool: string; input: unknown; isRunning: boolean; output?: unknown }[],
): Promise<Card[] | null> {
  const ours = calls.filter(call => CARD_TOOL.test(call.tool))
  const kb = ours.flatMap(call => {
    if (!KB_TOOL.test(call.tool)) return []
    const entry = kbEntry(call.tool, call.input, call.isRunning, call.output)
    return entry === null ? [] : [entry]
  })
  const found: Card[] = []
  if (kb.length > 0) {
    const turn = kb.some(entry => entry.isRunning) ? await read($, spin) : 0
    const rows = kbRows(kb, turn)
    found.push({ title: 'knowledge base', rows, legend: rows.some(row => row.right?.includes('▰') === true) ? RELIABILITY_LEGEND : undefined })
  }
  for (const call of ours) {
    if (KB_TOOL.test(call.tool) || call.isRunning) continue
    const text = textOf(call.output)
    const card = text === null ? null : cardOf(call.tool, text)
    if (card !== null) found.push(card)
  }
  return found.length === 0 ? null : found
}
