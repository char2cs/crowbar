import type { LayoutNode } from '../layout/layout-node'
import type { PaneGroup } from '../pane/pane-group'
import type { ViewRecord } from './view-record'

export interface ViewState {
  panes: Record<string, PaneGroup>
  views: Record<string, ViewRecord>
  viewOrder: string[]
  activeViewId: string | null
  activeViewByProject: Record<string, string>
  activeProjectId: string | null
  stage: LayoutNode
  bottomLayout: LayoutNode
  activePaneId: string
  mostRecentActivePaneIds: string[]
  fullscreenPaneId: string | null
}
