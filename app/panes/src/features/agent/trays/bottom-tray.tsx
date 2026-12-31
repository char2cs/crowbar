import { useState } from 'react'
import { CaretDownIcon, CaretUpIcon } from '@phosphor-icons/react'
import { summarizeRows, windowRows } from '@/features/agent/trays/row/tray-rows'
import { TrayRowView } from '@/features/agent/trays/row/tray-row-view'
import { useWorkRows } from '@/features/agent/trays/row/use-work-rows'
import { useCoarsePointer } from '@/lib/interaction/coarse-pointer'

const CARET_PX = 12

type View = ReturnType<typeof windowRows>

function foldedLabel(more: NonNullable<View['more']>): string {
  const running = more.running > 0 ? ` · ${more.running} running` : ''
  return `${more.hidden} more${running}`
}

function SummaryRow({
  summary,
  expanded,
  onToggle,
}: {
  summary: string
  expanded: boolean
  onToggle: () => void
}) {
  return (
    <li className="tray-more tray-summary">
      <button type="button" aria-expanded={expanded} aria-label={summary} onClick={onToggle}>
        <span className="tray-summary-counts">{summary}</span>
        {expanded ? <CaretUpIcon size={CARET_PX} /> : <CaretDownIcon size={CARET_PX} />}
      </button>
    </li>
  )
}

function FoldRow({
  view,
  expanded,
  onToggle,
}: {
  view: View
  expanded: boolean
  onToggle: () => void
}) {
  const label = view.more ? foldedLabel(view.more) : 'Show fewer'
  return (
    <li className="tray-more">
      <button type="button" aria-expanded={expanded} onClick={onToggle}>
        {view.more ? <CaretDownIcon size={CARET_PX} /> : <CaretUpIcon size={CARET_PX} />}
        <span>{label}</span>
      </button>
    </li>
  )
}

function EntryRow({
  entry,
  onStopShell,
}: {
  entry: View['entries'][number]
  onStopShell?: (shellId: string) => void
}) {
  if (entry.type === 'row') return <TrayRowView row={entry.row} onStop={onStopShell} />
  return (
    <li className="tray-group" role="presentation">
      {entry.text}
    </li>
  )
}

export function BottomTray({
  chatId,
  onStopShell,
}: {
  chatId: string
  onStopShell?: (shellId: string) => void
}) {
  const rows = useWorkRows(chatId)
  const touch = useCoarsePointer()
  const [expanded, setExpanded] = useState(false)
  if (rows.length === 0) return null
  const grouped = touch && rows.length > 1
  const view = windowRows(rows, expanded || grouped ? 'expanded' : 'folded')
  const toggle = () => setExpanded((open) => !open)
  const showFold = !grouped && (view.more || view.canCollapse)
  return (
    <div className="tray-bottom" data-testid="agent-bottom-tray">
      <ul className="tray-list">
        {grouped && (
          <SummaryRow summary={summarizeRows(rows)} expanded={expanded} onToggle={toggle} />
        )}
        {(!grouped || expanded) &&
          view.entries.map((entry) => (
            <EntryRow
              key={entry.type === 'row' ? entry.row.id : entry.id}
              entry={entry}
              onStopShell={onStopShell}
            />
          ))}
        {showFold && <FoldRow view={view} expanded={expanded} onToggle={toggle} />}
      </ul>
    </div>
  )
}
