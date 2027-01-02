import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import { chatStore } from '@/features/agent/stores/chat-store'
import {
  claimSend,
  inOrder,
  namedBy,
  savedSend,
} from '@/features/agent/stores/sending/unanswered/saved-sends'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'

const NONE: UnansweredSend[] = []

export const unansweredOf = (chatId: string): UnansweredSend[] =>
  chatStore.getState().unanswered[chatId] ?? NONE

export function writeUnanswered(chatId: string, next: UnansweredSend[]): void {
  const { unanswered } = chatStore.getState()
  chatStore.setState({ unanswered: { ...unanswered, [chatId]: next } })
}

const without = (chatId: string, requestId: string) =>
  unansweredOf(chatId).filter((held) => held.requestId !== requestId)

export function showUnanswered(chatId: string, send: UnansweredSend): void {
  writeUnanswered(chatId, inOrder([...without(chatId, send.requestId), send]))
}

export function hideUnanswered(chatId: string, requestId: string): void {
  const left = without(chatId, requestId)
  if (left.length < unansweredOf(chatId).length) writeUnanswered(chatId, left)
}

export function closeSend(chatId: string, requestId: string): UnansweredSend | null {
  hideUnanswered(chatId, requestId)
  return claimSend(chatId, requestId)
}

export function putBack(chatId: string, text: string): void {
  writeDraft(chatId, [readDraft(chatId), text].filter(Boolean).join('\n\n'))
}

function dropGone(chatId: string, requestId: string): void {
  hideUnanswered(chatId, requestId)
  const { sending } = chatStore.getState()
  const left = (sending[chatId] ?? []).filter((i) => !i.unsent || i.requestId !== requestId)
  if (left.length < (sending[chatId]?.length ?? 0)) {
    chatStore.setState({ sending: { ...sending, [chatId]: left } })
  }
}

function onStorage({ key }: StorageEvent): void {
  const name = namedBy(key)
  if (!name || !chatStore.getState().unanswered[name.chatId]) return
  const send = savedSend(name.chatId, name.requestId)
  if (!send) return dropGone(name.chatId, name.requestId)
  const isOnItsWay = send.busy ?? send.unsent
  if (!isOnItsWay) showUnanswered(name.chatId, send)
}

export function followSavedSends(): () => void {
  window.addEventListener('storage', onStorage)
  return () => window.removeEventListener('storage', onStorage)
}

function forgetUnanswered(chatId: string): void {
  const { [chatId]: _forgotten, ...unanswered } = chatStore.getState().unanswered
  chatStore.setState({ unanswered })
}
forgetWithChat(forgetUnanswered)
