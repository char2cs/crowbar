import type { WorkspaceLayoutRecord } from '@/lib/persistence/layout/workspace-layout-record'
import type { PaneGroup } from '@/features/panes/types/pane-group'
import type { LayoutNode } from '@/features/panes/types/layout-node'
import type { ViewRecord } from '@/features/panes/types/view-record'
import type { PaneContent } from '@/features/panes/types/pane-content'

export interface WorkspaceLayout extends WorkspaceLayoutRecord {
  panes: Record<string, PaneGroup>
  views?: Record<string, ViewRecord>
  viewOrder?: string[]
  activeViewId?: string | null
  activeViewByProject?: Record<string, string>
  stage?: LayoutNode
  bottomLayout: LayoutNode
  activePaneId: string
  mostRecentActivePaneIds: string[]
  buffers: PaneContent[]
}
