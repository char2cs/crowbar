import type { ReactNode } from 'react'
import { SidebarRow } from '@/components/sidebar/row/sidebar-row'
import { TOUCH_ROW_METRICS, rowIndent } from '@/components/sidebar/row/row-metrics'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/sidebar-row'
import { childrenByParent } from './children-by-parent'

interface SnapshotTreeProps {
  rows: SidebarRowType[]
  collapsed: string[]
  onOpen: (id: string) => void
  onFold: (id: string) => void
  wrapRow?: (id: string, row: ReactNode) => ReactNode
}

export function SnapshotTree({
  rows,
  collapsed,
  onOpen,
  onFold,
  wrapRow = (_, row) => row,
}: SnapshotTreeProps) {
  const byParent = childrenByParent(rows)
  const folded = new Set(collapsed)
  const renderRow = (row: SidebarRowType, depth: number) => {
    const isFolder = row.kind === 'folder'
    const isFolded = folded.has(row.id)
    return (
      <div key={row.id}>
        {wrapRow(
          row.id,
          <div style={{ marginInlineStart: rowIndent(depth, TOUCH_ROW_METRICS) }}>
            <SidebarRow
              row={row}
              onOpen={isFolder ? onFold : onOpen}
              folded={isFolder ? isFolded : undefined}
              hasViewIdle
            />
          </div>,
        )}
        {!isFolded && (byParent.get(row.id) ?? []).map((child) => renderRow(child, depth + 1))}
      </div>
    )
  }
  return <>{(byParent.get(null) ?? []).map((row) => renderRow(row, 0))}</>
}
