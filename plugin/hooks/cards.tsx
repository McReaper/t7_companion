import { atom, read } from 'claude-code'
import type { On } from 'claude-code'

import { clock, liveSeconds } from './build'
import { doneLine, runningLine, summaryOf, T7KB_TOOL } from './activity'
import type { ActivityLine } from './activity'
import { gdtEditCard, gdtFindCard, gdtGetCard, gdtRefsCard, gdtSchemaCard } from './gdt-cards'
import { TERMINAL_ORANGE } from './look'

// Reading t7kb tools' answers (the band and the transcript's summary lines
// draw from it), and the T7 Companion panel.
// Every state reads by its shape: ✓ done, ✗ failed, ▲ warning, ● running,
// ○ to come.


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


// ---- the panel ----

export const PANEL = 't7kb-panel'

// The values the panel reads, as register.tsx keeps them (the same keys and
// shape tags as there).
const followed = atom({ plugin: 't7kb', key: 'build' } as const, null, { shape: 'build-2' })
const tick = atom({ plugin: 't7kb', key: 'tick' } as const, 0)
const heardLog = atom({ plugin: 't7kb', key: 'heard' } as const, [])
const lookups = atom({ plugin: 't7kb', key: 'lookups' } as const, [])

const STAGE_MARK = { done: '✓', failed: '✗', running: '●', planned: '○' } as const

/** Hooks the cards, the panel and its command. */
export function cards(on: On): void {
  // Each run of t7kb calls keeps one line in the transcript, what they found
  // (`t7kb · 2 searches · 6 docs read · gdt_get ▲40`); the band above the
  // prompt listed them one by one while Claude worked. ctrl+o shows them raw.
  on('ui.render', { component: 'ToolGroup' }, async ($, e, next) => {
    if (e.props.isExpanded) return next(e)
    const summary = summaryOf(e.props.calls.filter(call => T7KB_TOOL.test(call.tool)).map(lineOf))
    if (summary === null) return next(e)
    const line = await next(e)
    const { Box, Text } = $.ui.resolve(e)
    return (
      <Box flexDirection="column">
        {line}
        <Text dimColor wrap="truncate-end">{`  ${summary}`}</Text>
      </Box>
    )
  })
  on('ui.render', { component: 'ToolUse' }, async ($, e, next) => {
    if (!T7KB_TOOL.test(e.props.tool) || e.props.isExpanded === true) return next(e)
    const summary = summaryOf([lineOf(e.props)])
    if (summary === null) return next(e)
    const row = await next(e)
    const { Box, Text } = $.ui.resolve(e)
    return (
      <Box flexDirection="column">
        {row}
        <Text dimColor wrap="truncate-end">{`  ${summary}`}</Text>
      </Box>
    )
  })
  // ...whose raw result the summary stands for
  on('ui.render', { component: 'ToolResult' }, ($, e, next) => {
    if (!T7KB_TOOL.test(e.props.tool) || e.props.isExpanded === true || e.props.isErrored) return next(e)
    return $.ui.resolve(e).Box({})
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

/** A call of a run, as the band lists it. */
function lineOf(call: { tool: string; input: unknown; isRunning: boolean; isErrored: boolean; output?: unknown }): ActivityLine {
  return call.isRunning ? runningLine('', call.tool, call.input) : doneLine('', call.tool, call.input, call.isErrored, call.output)
}
