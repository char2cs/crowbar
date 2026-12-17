import type { AgentChat } from '@/features/agent/api/agent-chat-reads'
import type { ChatType } from '@/lib/dto/chat-type'

export interface ChatEntity extends AgentChat {
  projectId: string
  repoId: string
  type?: ChatType
}

export type ChatFrameData = Omit<ChatEntity, 'workspaceId' | 'projectId' | 'repoId'> &
  Partial<Pick<ChatEntity, 'workspaceId' | 'projectId' | 'repoId'>> & { spaceId?: string }

export function chatEntityOf(data: ChatFrameData): ChatEntity {
  return {
    ...data,
    workspaceId: data.workspaceId ?? data.id,
    projectId: data.projectId ?? data.spaceId ?? '',
    repoId: data.repoId ?? '',
  }
}
