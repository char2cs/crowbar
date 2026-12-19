<<<<<<< HEAD:app/panes/src/features/agent/hooks/use-chat-title.ts
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'
import { selectAgentChat, useSelect } from '@/core/entities/selection/select'
=======
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'
import { selectAgentChat, useSelect } from '@/core/entities/selection/select'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/hooks/chat/use-chat-title.ts

function chatTitleOf(chat: AgentChat | undefined): string | null {
  if (!chat) return null
  return chat.title || UNTITLED_CHAT_LABEL
}

export function useChatTitle(chatId: string): string | null {
  return useSelect((s) => chatTitleOf(selectAgentChat(s, chatId)))
}
