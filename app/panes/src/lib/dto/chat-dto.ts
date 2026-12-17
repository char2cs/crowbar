import type { ChatType } from '@/lib/dto/chat-type'

export interface ChatDto {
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
