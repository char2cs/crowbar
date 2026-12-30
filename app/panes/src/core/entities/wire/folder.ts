import type { FlowName } from '@/sdk/host/flow-name'

interface FolderStyle {
  icon?: string
  label?: string
  subtext?: string
  titleFrom?: string
  view?: string
  font?: string
}

interface FolderOptions {
  newestFirst?: boolean
  folded?: boolean
  fixed?: boolean
  attention?: 'waiting' | 'failed'
  flow?: FlowName
}

export interface Folder {
  id: string
  spaceId: string
  parentId?: string
  order: number
  owner: string
  ownerKey?: string
  path?: string
  style: FolderStyle
  options?: FolderOptions
  working?: boolean
  state: { kind: 'ready' | 'busy' | 'failed'; operation?: string; reason?: string }
  forThread?: string
  detached?: boolean
  rev: number
  enabled: boolean
  writeDeny: { denied: boolean; reason?: string }
}
