import type { SidebarPaneZone } from './sidebar-pane-zone'

export interface SidebarPaneHit {
  kind: 'pane'
  paneId: string
  zone: SidebarPaneZone
}
