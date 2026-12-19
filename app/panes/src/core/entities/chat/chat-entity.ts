<<<<<<< HEAD:app/panes/src/core/entities/chat/chat-entity.ts
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { ChatType } from '@/lib/dto/chat/chat-type'
import type { ChatFrameData } from '@/core/entities/chat/chat-frame-data'
=======
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { ChatType } from '@/lib/dto/chat/chat-type'
import type { ChatFrameData } from '@/core/entities/chat/chat-frame-data'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/core/entities/chat-entity.ts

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
