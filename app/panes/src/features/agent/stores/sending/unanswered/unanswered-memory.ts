import { chatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'
import { createLocalRecord } from '@/lib/persistence/local-record'

const saved = createLocalRecord<UnansweredSend[]>('crowbar:unanswered:v1')

export const savedSends = saved.read
export const forgetSavedSends = saved.forget

function keep(chatId: string, { sending, unanswered }: ChatStoreState): void {
  const inFlight = (sending[chatId] ?? []).filter((item) => !item.acked && !item.carried)
  const open = [...(unanswered[chatId] ?? []), ...inFlight]
  if (open.length === 0) return saved.forget(chatId)
  saved.write(chatId, open)
}

function changedIn(now: Record<string, unknown>, before: Record<string, unknown>): string[] {
  if (now === before) return []
  const chats = new Set([...Object.keys(now), ...Object.keys(before)])
  return [...chats].filter((chatId) => now[chatId] !== before[chatId])
}

function keepChanged(state: ChatStoreState, prev: ChatStoreState): void {
  const sends = changedIn(state.sending, prev.sending)
  const open = changedIn(state.unanswered, prev.unanswered)
  for (const chatId of new Set([...sends, ...open])) keep(chatId, state)
}
chatStore.subscribe(keepChanged)
