import type { AgentChat } from '@/core/entities/wire/chat/agent-chat'
import { UNTITLED_CHAT_LABEL } from '@/core/entities/wire/chat/agent-chat'
import { selectAgentChat, useSelect } from '@/core/entities/selection/select'

function chatTitleOf(chat: AgentChat | undefined): string | null {
  if (!chat) return null
  return chat.title || UNTITLED_CHAT_LABEL
}

export function useChatTitle(chatId: string): string | null {
  return useSelect((s) => chatTitleOf(selectAgentChat(s, chatId)))
}
