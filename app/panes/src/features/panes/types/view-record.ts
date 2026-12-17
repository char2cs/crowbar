import type { LayoutNode } from './layout-node'

export interface ViewRecord {
  id: string
  projectId: string
  layout: LayoutNode
  pinned?: boolean
}
