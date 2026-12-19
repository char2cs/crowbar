import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { ChatType } from '@/lib/dto/chat/chat-type'
import type { ChatFrameData } from '@/core/entities/chat/chat-frame-data'

export interface ChatEntity extends AgentChat {
  projectId: string
  repoId: string
  type?: ChatType
}

export function chatEntityOf(data: ChatFrameData): ChatEntity {
  return {
    ...data,
    workspaceId: data.workspaceId ?? data.id,
    projectId: data.projectId ?? data.spaceId ?? '',
    repoId: data.repoId ?? '',
  }
}
