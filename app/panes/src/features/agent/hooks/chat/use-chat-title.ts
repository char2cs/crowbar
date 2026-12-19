import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'
import { selectAgentChat, useSelect } from '@/core/entities/selection/select'

function chatTitleOf(chat: AgentChat | undefined): string | null {
  if (!chat) return null
  return chat.title || UNTITLED_CHAT_LABEL
}

export function useChatTitle(chatId: string): string | null {
  return useSelect((s) => chatTitleOf(selectAgentChat(s, chatId)))
}
