import type { ChatType } from '@/lib/dto/chat/chat-type'

export interface Chat {
  id: string
  type?: ChatType
  parentId?: string
  workspaceId?: string
  title: string
  order: number
  createdAt?: string
}
