import type { PointerEvent, RefObject } from 'react'
import type { GhostRows } from '@/components/layout/drag-ghost/ghost-rows'
import type { RowDragExtra } from '@/components/sidebar/row/drag/row-drag-extra'
import type { SidebarPaneHit } from '@/components/sidebar/drop/sidebar-pane-hit'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'

export interface SidebarDrag {
  dragging: boolean
  draggingIds: ReadonlySet<string>
  nestTargetId: string | null
  paneHit: SidebarPaneHit | null
  ghostRows: GhostRows | null
  ghostRef: RefObject<HTMLDivElement | null>
  ghostOrigin: { x: number; y: number } | null
  attachDropLine(el: HTMLDivElement | null): void
  onPointerDownDrag(row: SidebarRow, e: PointerEvent): void
  dragProps(row: SidebarRow, extra?: RowDragExtra): Record<string, string | undefined>
}
