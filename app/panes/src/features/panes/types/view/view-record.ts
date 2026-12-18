import type { LayoutNode } from '../layout/layout-node'

export interface ViewRecord {
  id: string
  projectId: string
  layout: LayoutNode
  pinned?: boolean
}
