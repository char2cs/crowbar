import { createStore, useStore } from 'zustand'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import type { Expansion } from '@/features/agent/stores/prompt/expansion'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { TranscriptScrollPosition } from '@/features/agent/hooks/transcript/transcript-scroll-position'

export const chatStore = createStore<ChatStoreState>()(() => ({
  feeds: {},
  sending: {},
  unanswered: {},
  refused: {},
  presentations: {},
  expanded: {},
  scrollPositions: {},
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

export function getScrollPosition(chatId: string): TranscriptScrollPosition | null {
  return chatStore.getState().scrollPositions[chatId] ?? null
}

export function setScrollPosition(chatId: string, position: TranscriptScrollPosition): void {
  chatStore.setState(({ scrollPositions }) => ({
    scrollPositions: { ...scrollPositions, [chatId]: position },
  }))
}

function forgetScrollPosition(chatId: string) {
  const { [chatId]: _forgotten, ...scrollPositions } = chatStore.getState().scrollPositions
  chatStore.setState({ scrollPositions })
}
forgetWithChat(forgetScrollPosition)
