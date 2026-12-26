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
  const wiring = {
    byParent: childrenByParent(rows),
    folded: new Set(collapsed),
    onOpen,
    onFold,
    wrapRow,
  }
  return <Siblings wiring={wiring} parentId={null} depth={0} />
}

interface TreeWiring extends Pick<SnapshotTreeProps, 'onOpen' | 'onFold'> {
  byParent: ReturnType<typeof childrenByParent>
  folded: Set<string>
  wrapRow: NonNullable<SnapshotTreeProps['wrapRow']>
}

function Siblings({
  wiring,
  parentId,
  depth,
}: {
  wiring: TreeWiring
  parentId: string | null
  depth: number
}) {
  const siblings = wiring.byParent.get(parentId) ?? []
  return siblings.map((row) => <TreeRow key={row.id} wiring={wiring} row={row} depth={depth} />)
}

function TreeRow({
  wiring,
  row,
  depth,
}: {
  wiring: TreeWiring
  row: SidebarRowType
  depth: number
}) {
  const isFolder = row.kind === 'folder'
  const isFolded = wiring.folded.has(row.id)
  return (
    <div>
      {wiring.wrapRow(
        row.id,
        <div style={{ marginInlineStart: rowIndent(depth, TOUCH_ROW_METRICS) }}>
          <SidebarRow
            row={row}
            onOpen={isFolder ? wiring.onFold : wiring.onOpen}
            folded={isFolder ? isFolded : undefined}
            hasViewIdle
          />
        </div>,
      )}
      {!isFolded && <Siblings wiring={wiring} parentId={row.id} depth={depth + 1} />}
    </div>
  )
}
