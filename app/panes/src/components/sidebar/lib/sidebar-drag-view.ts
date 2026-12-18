import type { GhostRows } from '@/components/layout/ghost-rows'
import type { SidebarPaneHit } from './sidebar-pane-hit'

export interface SidebarDragView {
  startDragging(): void
  stopDragging(): void
  setDraggingIds(ids: ReadonlySet<string>): void
  setNestTargetId(id: string | null): void
  setPaneHit(hit: SidebarPaneHit | null): void
  setGhostRows(rows: GhostRows | null): void
}
