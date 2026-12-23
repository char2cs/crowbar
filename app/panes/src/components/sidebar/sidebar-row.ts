type SidebarRowKind = 'chat' | 'folder'

export type RowTone = 'neutral' | 'muted' | 'positive' | 'negative' | 'warning' | 'accent'

export interface RowSegment {
  text: string
  tone: RowTone
  mono: boolean
}

export interface RowBadge {
  icon?: string
  text?: string
  tooltip?: string
  tone: RowTone
  lead: boolean
}

export type RowMark = { kind: 'icon' | 'emoji' | 'image'; value: string }

export interface SidebarRow {
  id: string
  kind: SidebarRowKind
  parentId: string | null
  order: number
  rank?: number
  createdAt?: string
  label: string
  labelProvisional?: boolean
  workspaceId: string | null
  working: boolean
  hasView: boolean
  failure?: string
  subtitle?: RowSegment[]
  badges?: RowBadge[]
  mark?: RowMark
  mono?: boolean
}
