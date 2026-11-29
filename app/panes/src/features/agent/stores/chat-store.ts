import { createStore, useStore } from 'zustand'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import type { ChatPresentation } from '@/features/settings/lib/chat-presentation'
import type { OutboxItem } from '@/features/agent/stores/lib/outbox'
import type { Expansion } from '@/features/agent/stores/lib/expansion'
import type { ChatFeed } from '@/features/agent/stores/lib/transcript-items'

export interface ChatStoreState {
  feeds: Record<string, ChatFeed>
  outbox: Record<string, OutboxItem[]>
  presentations: Record<string, ChatPresentation>
  expanded: Record<string, Record<string, Expansion>>
}

export const chatStore = createStore<ChatStoreState>()(() => ({
  feeds: {},
  outbox: {},
  presentations: {},
  expanded: {},
}))

export function useChatStore<T>(selector: (state: ChatStoreState) => T): T {
  return useStore(chatStore, selector)
}

export function expand(chatId: string, entries: Record<string, Expansion>) {
  chatStore.setState(({ expanded }) => ({
    expanded: { ...expanded, [chatId]: { ...expanded[chatId], ...entries } },
  }))
}

export function toggleRow(chatId: string, id: string) {
  const open = chatStore.getState().expanded[chatId]?.[id]?.open ?? false
  expand(chatId, { [id]: { open: !open } })
}

function forgetExpanded(chatId: string) {
  const { [chatId]: _forgotten, ...expanded } = chatStore.getState().expanded
  chatStore.setState({ expanded })
}
forgetWithChat(forgetExpanded)

export function useRowOpen(chatId: string, id: string): boolean {
  return useChatStore((s) => s.expanded[chatId]?.[id]?.open ?? false)
}
