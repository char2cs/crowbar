import type { SidebarPaneZone } from '../drag/sidebar-pane-zone'

export interface SidebarPaneHit {
  kind: 'pane'
  paneId: string
  zone: SidebarPaneZone
}
