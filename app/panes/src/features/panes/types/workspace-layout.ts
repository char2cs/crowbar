import type { PaneGroup, LayoutNode, ViewRecord } from '@/features/panes/types/pane'
import type { PaneContent } from '@/features/panes/types/pane-content'

export interface WorkspaceLayout {
  workspaceId: string
  version?: number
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
  updatedAt: number
}
