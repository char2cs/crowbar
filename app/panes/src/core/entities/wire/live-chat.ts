import type { AgentChat } from '@/core/entities/wire/chat/agent-chat'

export interface LiveChat extends Omit<AgentChat, 'workspaceId' | 'parentId' | 'order'> {
  spaceId: string
  conversation?: { providerId: string; sessionId: string; state: string }
}
