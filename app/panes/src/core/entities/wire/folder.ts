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
  flow?: { ext: string; id: string }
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
  state: { kind: 'ready' | 'busy' | 'failed'; operation?: string; reason?: string }
  forThread?: string
  detached?: boolean
  rev: number
  enabled: boolean
  writeDeny: { denied: boolean; reason?: string }
  options?: FolderOptions
  working?: boolean
}
