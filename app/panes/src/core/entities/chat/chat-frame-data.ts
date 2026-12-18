import type { ChatEntity } from '@/core/entities/chat/chat-entity'

export type ChatFrameData = Omit<ChatEntity, 'workspaceId' | 'projectId' | 'repoId'> &
  Partial<Pick<ChatEntity, 'workspaceId' | 'projectId' | 'repoId'>> & { spaceId?: string }
