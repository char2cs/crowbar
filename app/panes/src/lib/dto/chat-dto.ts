export type ChatType = 'chat' | 'workflow'

export interface ChatDTO {
  id: string
  repoId: string
  projectId: string
  type?: ChatType
  workspaceId: string
  parentId?: string
  title: string
  order: number
  createdAt?: string
}
