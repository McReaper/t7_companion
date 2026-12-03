import type { Card, CardRow } from './cards'

// Cards for the GDT tools: an asset (gdt_get), where it is defined (gdt_find),
// what references it (gdt_refs), what its type declares (gdt_schema) and what
// an edit changes (gdt_edit). Each answer is t7kb's compact JSON.

const FIELDS_SHOWN = 8
const ROWS_SHOWN = 8

type Issue = { level?: unknown; field?: unknown; message?: unknown }
type Location = { file?: unknown; line?: unknown; type?: unknown; stock?: unknown; asset?: unknown; field?: unknown }

function json(text: string): Record<string, unknown> | null {
  try {
    const got: unknown = JSON.parse(text)
    return typeof got === 'object' && got !== null && !Array.isArray(got) ? (got as Record<string, unknown>) : null
  } catch {
    return null
  }
}

const str = (v: unknown) => (typeof v === 'string' ? v : v === undefined || v === null ? '' : String(v))
const where = (l: Location) => `${str(l.file)}${typeof l.line === 'number' ? `:${l.line}` : ''}`
const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

/** Issues worst first: ✗ an error, ▲ a warning. */
function issueRows(issues: unknown): CardRow[] {
  const list = (Array.isArray(issues) ? issues : []) as Issue[]
  return list
    .map((i): CardRow => ({ mark: i.level === 'error' ? '✗' : '▲', text: str(i.field) || 'asset', aside: str(i.message) }))
    .sort((a, b) => (a.mark === b.mark ? 0 : a.mark === '✗' ? -1 : 1))
}

/** Fields as `key  value`, the keys padded to one width. */
function fieldRows(fields: Record<string, string>, room: number): CardRow[] {
  const keys = Object.keys(fields)
  const shown = keys.slice(0, room)
  const width = Math.max(0, ...shown.map(k => k.length))
  return [
    ...shown.map((k): CardRow => ({ mark: '·', text: `${k.padEnd(width)}  ${fields[k] ?? ''}` })),
    ...(keys.length > shown.length ? [{ mark: '·', text: `… ${keys.length - shown.length} more fields (ctrl+o)`, isDim: true } as CardRow] : []),
  ]
}

/** `gdt_get`: the asset, where it lives, its own fields, then its issues. */
export function gdtGetCard(text: string): Card | null {
  const got = json(text)
  if (got === null || typeof got.own_fields !== 'object' || got.own_fields === null) return null
  const own = got.own_fields as Record<string, string>
  const inherited = (typeof got.inherited_fields === 'object' && got.inherited_fields !== null ? got.inherited_fields : {}) as Record<string, string>
  const others = (Array.isArray(got.other_definitions) ? got.other_definitions : []) as Location[]
  const issues = issueRows(got.issues)
  const rows: CardRow[] = [
    {
      mark: got.stock === true ? '○' : '●',
      text: str(got.type),
      right: `${where(got as Location)}${got.stock === true ? '  stock' : ''}`,
      isHead: true,
    },
    ...(str(got.parent) === '' ? [] : [{ mark: '·', text: `derived from ${str(got.parent)}`, aside: plural(Object.keys(inherited).length, 'field') + ' inherited' } as CardRow]),
    ...fieldRows(own, FIELDS_SHOWN),
    ...others.map((o): CardRow => ({ mark: '▲', text: 'also defined', right: where(o) })),
    ...issues,
  ]
  return {
    title: `asset ${str(got.asset)}`,
    rows,
    foot: issues.length === 0 ? '✓ no issue' : `${plural(issues.filter(i => i.mark === '✗').length, 'error')} · ${plural(issues.filter(i => i.mark === '▲').length, 'warning')}`,
    legend: str(got.hidden) || undefined,
  }
}

/** `gdt_find`: each GDT that defines the asset, yours ● and stock ○. */
export function gdtFindCard(text: string): Card | null {
  const got = json(text)
  if (got === null || !Array.isArray(got.definitions)) return null
  const defs = got.definitions as Location[]
  const width = Math.max(0, ...defs.map(d => where(d).length))
  return {
    title: `find ${str(got.asset)}`,
    rows:
      defs.length === 0
        ? [{ mark: '✗', text: 'in no GDT', aside: 'fine only if it ships in a stock fastfile' }]
        : defs.map((d): CardRow => ({ mark: d.stock === true ? '○' : '●', text: where(d).padEnd(width), right: `${str(d.type)}${d.stock === true ? '  stock' : ''}` })),
    foot: defs.length > 1 ? `▲ defined ${defs.length} times: the last one loaded wins` : undefined,
    legend: defs.length > 0 ? '● your GDT · ○ a stock GDT' : undefined,
  }
}

/** `gdt_refs`: what points at the asset, by which field. */
export function gdtRefsCard(text: string): Card | null {
  const got = json(text)
  if (got === null || !Array.isArray(got.referenced_by)) return null
  const refs = got.referenced_by as Location[]
  const shown = refs.slice(0, ROWS_SHOWN)
  const width = Math.max(0, ...shown.map(r => `${str(r.asset)}.${str(r.field)}`.length))
  return {
    title: `refs ${str(got.asset)}`,
    rows: [
      { mark: '◆', text: refs.length === 0 ? 'nothing references it' : `referenced by ${plural(refs.length, 'asset')}`, isHead: true },
      ...shown.map((r): CardRow => ({ mark: '·', text: `${str(r.asset)}.${str(r.field)}`.padEnd(width), right: `${str(r.type)}  ${where(r)}` })),
      ...(refs.length > shown.length ? [{ mark: '·', text: `… ${refs.length - shown.length} more (ctrl+o)`, isDim: true } as CardRow] : []),
    ],
    legend: str(got.note) || undefined,
  }
}

type Entry = { name?: unknown; kind?: unknown; default?: unknown; title?: unknown; asset_type?: unknown; options?: unknown }
type Slot = { name?: unknown; gdt_field?: unknown; semantic?: unknown; default_image?: unknown }

/** `gdt_schema`: the type's fields, and a material type's texture slots. */
export function gdtSchemaCard(text: string): Card | null {
  const got = json(text)
  if (got === null || !Array.isArray(got.entries)) return null
  const entries = got.entries as Entry[]
  const shown = entries.slice(0, ROWS_SHOWN)
  const width = Math.max(0, ...shown.map(e => str(e.name).length))
  const techset = (typeof got.techset === 'object' && got.techset !== null ? got.techset : null) as {
    material_type?: unknown
    category?: unknown
    textures?: unknown
  } | null
  const slots = (Array.isArray(techset?.textures) ? techset.textures : []) as Slot[]
  const kindOf = (e: Entry) =>
    `${str(e.kind)}${str(e.asset_type) === '' ? '' : ` → ${str(e.asset_type)}`}${str(e.default) === '' ? '' : ` = ${str(e.default)}`}`
  return {
    title: `schema ${str(got.type)}${techset === null ? '' : ` · ${str(techset.material_type)}`}`,
    rows: [
      ...(techset === null
        ? []
        : [
            { mark: '◆', text: `${plural(slots.length, 'texture slot')}`, right: str(techset.category), isHead: true } as CardRow,
            ...slots.map((s): CardRow => ({ mark: '▣', text: str(s.gdt_field) || str(s.name), right: `${str(s.semantic)}${str(s.default_image) === '' ? '' : `  ${str(s.default_image)}`}` })),
          ]),
      { mark: '◆', text: `${plural(Number(got.count ?? entries.length), 'field')}`, right: str(got.deffile), isHead: true },
      ...shown.map((e): CardRow => ({ mark: '·', text: str(e.name).padEnd(width), aside: str(e.title), right: kindOf(e) })),
      ...(entries.length > shown.length ? [{ mark: '·', text: `… ${entries.length - shown.length} more (ctrl+o)`, isDim: true } as CardRow] : []),
    ],
    legend: str(got.note) || undefined,
  }
}

type EditResult = { file?: unknown; asset?: unknown; type?: unknown; created?: unknown; changes?: unknown; issues?: unknown; written?: unknown }

/** One change line of `gdt_edit`: + added, ~ changed, − removed. */
export function changeRow(line: string): CardRow {
  const changed = /^~ (\S+): "(.*)" -> "(.*)"$/.exec(line)
  if (changed) return { mark: '~', text: changed[1] ?? '', right: `${changed[2]} → ${changed[3]}` }
  const added = /^\+ (\S+) = "(.*)"$/.exec(line)
  if (added) return { mark: '+', text: added[1] ?? '', right: added[2] ?? '' }
  const asset = /^\+ asset "(.+)" \((\d+) fields\)$/.exec(line)
  if (asset) return { mark: '+', text: `new asset ${asset[1]}`, right: `${asset[2]} fields`, isHead: true }
  const removed = /^- (\S+)$/.exec(line)
  if (removed) return { mark: '−', text: removed[1] ?? '' }
  return { mark: '·', text: line }
}

/** `gdt_edit`: each asset's changes and issues, and whether it was saved. */
export function gdtEditCard(text: string): Card | null {
  const got = json(text)
  if (got === null) return null
  const results = (Array.isArray(got.results) ? got.results : 'changes' in got ? [got] : null) as EditResult[] | null
  if (results === null) return null
  const isBatch = results.length > 1
  const rows = results.flatMap((r): CardRow[] => [
    ...(isBatch ? [{ mark: '◆', text: str(r.asset), right: `${r.created === true ? 'new ' : ''}${str(r.type)}`, isHead: true } as CardRow] : []),
    ...((Array.isArray(r.changes) ? r.changes : []) as string[]).map(changeRow),
    ...issueRows(r.issues),
  ])
  const errors = rows.filter(r => r.mark === '✗').length
  const only = results[0]
  return {
    title: isBatch
      ? `edit ${str(got.file)} · ${plural(results.length, 'asset')}`
      : `edit ${str(only?.asset)}${only?.created === true ? ` · new ${str(only.type)}` : ''}`,
    rows: rows.length === 0 ? [{ mark: '·', text: 'no change' }] : rows,
    foot:
      got.written === true
        ? `✓ saved to ${str(got.file || only?.file)}`
        : errors > 0
          ? `✗ not saved: ${plural(errors, 'error')} to fix first`
          : '○ dry run: nothing saved yet (write=true saves it)',
  }
}
