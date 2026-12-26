import { useShallow } from 'zustand/react/shallow'
import { selectAgentChat, useSelect } from '@/core/entities/selection/select'
import type { SelectState } from '@/core/entities/selection/select-state'
import type { RecentsChat } from './recents-chat'

function recentsChatOf(s: SelectState, workspaceId: string, chatId: string): RecentsChat | null {
  const chat = selectAgentChat(s, chatId)
  if (!chat) return null
  return {
    id: chat.id,
    title: chat.title,
    workspaceId: chat.workspaceId || workspaceId,
    working: chat.working ?? false,
  }
}

export function useRecentsChat(workspaceId: string, chatId: string): RecentsChat | null {
  return useSelect(useShallow((s) => recentsChatOf(s, workspaceId, chatId)))
}
