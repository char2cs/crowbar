interface RowCountsProps {
  added: number
  deleted: number
  compact: boolean
}

export function RowCounts({ added, deleted, compact }: RowCountsProps) {
  if (Math.max(added, deleted) <= 0) return null
  return (
    <span className="ch-counts" data-compact={compact}>
      {added > 0 && <span data-tone="positive">+{added}</span>}
      {deleted > 0 && <span data-tone="negative">-{deleted}</span>}
    </span>
  )
}
