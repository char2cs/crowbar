import type { TrayRow } from '@/features/agent/trays/row/tray-row'

type TrayEntry = { type: 'label'; id: string; text: string } | { type: 'row'; row: TrayRow }

interface TrayWindow {
  entries: TrayEntry[]
  more: { hidden: number; running: number } | null
  canCollapse: boolean
}

const MAX_ROWS = 4

const GROUPS: { kind: TrayRow['kind']; label: string; nouns: [string, string] }[] = [
  { kind: 'subagent', label: 'Subagents', nouns: ['subagent', 'subagents'] },
  { kind: 'shell', label: 'Shells', nouns: ['shell', 'shells'] },
  { kind: 'monitor', label: 'Monitors', nouns: ['monitor', 'monitors'] },
]
const GROUP_LABELS = Object.fromEntries(GROUPS.map((g) => [g.kind, g.label])) as Record<
  TrayRow['kind'],
  string
>
const rank = (row: TrayRow) => GROUPS.findIndex((g) => g.kind === row.kind)

function entriesFor(shown: TrayRow[]): TrayEntry[] {
  const labelled = new Set(shown.map((row) => row.kind)).size > 1
  return shown.flatMap((row, at): TrayEntry[] => {
    const startsGroup = labelled && row.kind !== shown[at - 1]?.kind
    const label: TrayEntry[] = startsGroup
      ? [{ type: 'label', id: `label:${row.kind}`, text: GROUP_LABELS[row.kind] }]
      : []
    return [...label, { type: 'row', row }]
  })
}

export function windowRows(rows: TrayRow[], mode: 'folded' | 'expanded'): TrayWindow {
  const expanded = mode === 'expanded'
  const ordered = [...rows].sort((a, b) => rank(a) - rank(b))
  const folds = ordered.length > MAX_ROWS && !expanded
  const shown = folds ? ordered.slice(0, MAX_ROWS - 1) : ordered
  const hidden = ordered.slice(shown.length)
  return {
    entries: entriesFor(shown),
    more: folds
      ? { hidden: hidden.length, running: hidden.filter((row) => row.status === 'running').length }
      : null,
    canCollapse: expanded && ordered.length > MAX_ROWS,
  }
}

export function summarizeRows(rows: TrayRow[]): string {
  return GROUPS.flatMap(({ kind, nouns }) => {
    const n = rows.filter((row) => row.kind === kind).length
    return n > 0 ? [`${n} ${nouns[n === 1 ? 0 : 1]}`] : []
  }).join(' · ')
}
