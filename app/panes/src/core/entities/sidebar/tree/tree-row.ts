export const RANK = { folder: 0, threadFolder: 1, thread: 2 } as const

export interface TreeRow {
  id: string
  kind: 'folder' | 'chat'
  rank: (typeof RANK)[keyof typeof RANK]
  parentId: string | null
  order: number
  createdAt?: string
  label: string
  working: boolean
  failure?: string
}
