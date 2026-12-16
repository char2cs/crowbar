type SidebarRowKind = 'chat' | 'folder'

export interface SidebarRow {
  id: string
  kind: SidebarRowKind
  parentId: string | null
  order: number
  createdAt?: string
  label: string
  labelProvisional?: boolean
  workspaceId: string | null
  working: boolean
  hasView: boolean
}
