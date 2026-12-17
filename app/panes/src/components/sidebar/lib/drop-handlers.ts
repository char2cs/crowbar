import type { DropMode } from '@/components/tree-dnd/drop-mode'
import type { SidebarPaneZone } from '@/components/sidebar/lib/sidebar-pane-zone'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'

export interface DropHandlers {
  subjectsFor(rowId: string): SidebarRow[]
  onDrop(
    subjects: SidebarRow[],
    target: SidebarRow,
    mode: DropMode,
    targetInRecents?: boolean,
  ): void
  onPaneDrop(subjects: SidebarRow[], paneId: string, zone: SidebarPaneZone): void
}
