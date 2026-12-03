import { atom, read } from 'claude-code'
import type { EngineInterface, On } from 'claude-code'

import { clock, liveSeconds } from './build'
import { TERMINAL_ORANGE } from './look'

// Cards in place of t7kb tools' raw results, and the T7 Companion panel.
// Every state reads by its shape: ✓ done, ✗ failed, ▲ warning, ● running,
// ○ to come.

/** A t7kb tool under the plugin's server or a hand-registered one. */
export const CARD_TOOL = /^mcp__.*t7kb.*__(build|gdt_check|search)$/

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
export type CardRow = { mark: '✓' | '✗' | '▲' | '●' | '○' | '·'; text: string; aside?: string }
/** A card: its title, its rows, and a line under them. */
export type Card = { title: string; rows: CardRow[]; foot?: string }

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

/** `search`'s hits: each title and its source, the code part apart. */
export function searchCard(text: string): Card | null {
  const lines = text.split(/\r?\n/)
  const rows: CardRow[] = []
  let part = ''
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i] ?? ''
    if (/^\S.*:$/.test(line)) {
      part = line.slice(0, -1)
      rows.push({ mark: '·', text: part })
      continue
    }
    const hit = /^\s*(\d+)\.\s+(\S+)\s+\(([^)]+)\)/.exec(line)
    if (hit) {
      const title = (lines[i + 1] ?? '').trim()
      rows.push({ mark: '○', text: `${hit[1]}. ${title}`, aside: hit[3] })
    }
  }
  if (!rows.some(r => r.mark === '○')) return null
  return { title: 'search', rows }
}

export function cardOf(tool: string, text: string): Card | null {
  if (tool.endsWith('__build')) return buildCard(text)
  if (tool.endsWith('__gdt_check')) return gdtCard(text)
  if (tool.endsWith('__search')) return searchCard(text)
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

const STAGE_MARK = { done: '✓', failed: '✗', running: '●', planned: '○' } as const

/** Hooks the cards, the panel and its command. */
export function cards(on: On): void {
  // Under a t7kb tool's own row, its result as a card; ctrl+o shows it raw.
  on('ui.render', { component: 'ToolResult' }, ($, e, next) => {
    if (!CARD_TOOL.test(e.props.tool) || e.props.isExpanded === true) return next(e)
    const text = textOf(e.props.output)
    const card = text === null || e.props.isErrored ? null : cardOf(e.props.tool, text)
    if (card === null) return next(e)
    return cardNode($.ui.resolve(e), card)
  })

  // A run of calls folded into one line (`Called plugin:t7kb:t7kb`), which
  // draws no result: its t7kb calls' cards under the line.
  on('ui.render', { component: 'ToolGroup' }, async ($, e, next) => {
    if (e.props.isExpanded) return next(e)
    const found = e.props.calls.flatMap(call => {
      if (!CARD_TOOL.test(call.tool) || call.isRunning || call.isErrored) return []
      const text = textOf(call.output)
      const card = text === null ? null : cardOf(call.tool, text)
      return card === null ? [] : [card]
    })
    if (found.length === 0) return next(e)
    const line = await next(e)
    const els = $.ui.resolve(e)
    const { Box } = els
    return (
      <Box flexDirection="column">
        {line}
        {found.map(card => cardNode(els, card))}
      </Box>
    )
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
      {card.rows.map(row =>
        row.mark === '·' ? (
          <Text dimColor>{row.text}</Text>
        ) : (
          <Text wrap="truncate-end">
            {`${row.mark} ${row.text}`}
            {row.aside !== undefined && row.aside !== '' && <Text dimColor>{`  ${row.aside}`}</Text>}
          </Text>
        ),
      )}
      {card.foot !== undefined && <Text bold>{card.foot}</Text>}
    </Box>
  )
}
