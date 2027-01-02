interface FolderStyle {
  icon?: string
  label?: string
  subtext?: string
  titleFrom?: string
  view?: string
  font?: string
}

export interface Folder {
  id: string
  spaceId: string
  parentId?: string
  parentThreadId?: string
  order: number
  owner: string
  ownerKey?: string
  path?: string
  style: FolderStyle
  state: { kind: 'ready' | 'busy' | 'failed'; operation?: string; reason?: string }
  forThread?: string
  detached?: boolean
  rev: number
  enabled: boolean
  writeDeny: { denied: boolean; reason?: string }
}
