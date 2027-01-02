import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import { isShown } from '@/features/agent/stores/sending/sending'
import {
  forgetSavedSends,
  savedSends,
} from '@/features/agent/stores/sending/unanswered/unanswered-memory'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'

const RETRACTED = 'retracted'
const NONE: UnansweredSend[] = []

export function unansweredOf(chatId: string): UnansweredSend[] {
  return chatStore.getState().unanswered[chatId] ?? NONE
}

function write(chatId: string, next: UnansweredSend[]): void {
  const { unanswered } = chatStore.getState()
  chatStore.setState({ unanswered: { ...unanswered, [chatId]: next } })
}

export function recallUnanswered(chatId: string): void {
  if (chatStore.getState().unanswered[chatId]) return
  write(chatId, savedSends(chatId) ?? NONE)
}

export function holdUnanswered(chatId: string, send: UnansweredSend): void {
  recallUnanswered(chatId)
  const others = unansweredOf(chatId).filter((held) => held.requestId !== send.requestId)
  write(chatId, [...others, send])
  const feed = chatStore.getState().feeds[chatId]
  if (feed) settle(chatId, feed)
}

export function dropUnanswered(chatId: string, requestId: string): void {
  const held = unansweredOf(chatId)
  const left = held.filter((send) => send.requestId !== requestId)
  if (left.length < held.length) write(chatId, left)
}

export function putBack(chatId: string, text: string): void {
  writeDraft(chatId, [readDraft(chatId), text].filter(Boolean).join('\n\n'))
}

function isOpen({ requestId, takingBack }: UnansweredSend, { facts }: ChatFeed): boolean {
  return takingBack ? !(requestId in facts.prompts) : !isShown(requestId, facts)
}

function isTakenBack(send: UnansweredSend, feed: ChatFeed): boolean {
  return send.takingBack === true && feed.facts.prompts[send.requestId]?.state === RETRACTED
}

function settle(chatId: string, feed: ChatFeed): void {
  const held = unansweredOf(chatId)
  const left = held.filter((send) => isOpen(send, feed))
  if (left.length === held.length) return
  write(chatId, left)
  for (const send of held) if (isTakenBack(send, feed)) putBack(chatId, send.text)
}

function followFeeds(state: ChatStoreState, prev: ChatStoreState): void {
  if (state.feeds === prev.feeds) return
  for (const [chatId, feed] of Object.entries(state.feeds)) {
    if (feed === prev.feeds[chatId]) continue
    recallUnanswered(chatId)
    settle(chatId, feed)
  }
}
chatStore.subscribe(followFeeds)

function forgetUnanswered(chatId: string): void {
  const { [chatId]: _forgotten, ...unanswered } = chatStore.getState().unanswered
  chatStore.setState({ unanswered })
  forgetSavedSends(chatId)
}
forgetWithChat(forgetUnanswered)
