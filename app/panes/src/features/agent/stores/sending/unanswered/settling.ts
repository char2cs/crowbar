import { ENDING } from '@/features/agent/stores/sending/unanswered/ending/endings'
import { readPromptOutcomes } from '@/features/agent/api/chat/agent-chat-reads'
import type { PromptOutcome } from '@/features/agent/api/prompt/prompt-outcome'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import { promptSpoke } from '@/features/agent/stores/sending/take-back/newest-retractable'
import {
  endingOf,
  isFinal,
  outcomeInFeed,
} from '@/features/agent/stores/sending/unanswered/ending/ending-of'
import { flights } from '@/features/agent/stores/sending/unanswered/flights'
import {
  claimSend,
  savedSend,
  savedSends,
  saveSend,
} from '@/features/agent/stores/sending/unanswered/saved-sends'
import {
  closeSend,
  hideUnanswered,
  putBack,
  showUnanswered,
  unansweredOf,
  writeUnanswered,
} from '@/features/agent/stores/sending/unanswered/unanswered'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'

const feedOf = (chatId: string) => chatStore.getState().feeds[chatId]

const openSends = (chatId: string) =>
  savedSends(chatId).filter((send) => !send.unsent && !flights.has(send.requestId))

const isUnchanged = (now: UnansweredSend, asked: UnansweredSend) =>
  JSON.stringify(now) === JSON.stringify(asked) && !flights.has(asked.requestId)

function end(chatId: string, send: UnansweredSend, outcome: PromptOutcome): void {
  const { requestId } = send
  const ending = endingOf(send, outcome)
  if (ending === ENDING.stays) return showUnanswered(chatId, send)
  if (ending === ENDING.hides) return hideUnanswered(chatId, requestId)
  const held = closeSend(chatId, requestId)
  const isOwed = ending === ENDING.givesBack && !promptSpoke(feedOf(chatId), requestId)
  if (held && isOwed) putBack(chatId, held.text)
}

function settle(chatId: string, asked: UnansweredSend, outcome: PromptOutcome | undefined): void {
  const now = savedSend(chatId, asked.requestId)
  if (!now) return hideUnanswered(chatId, asked.requestId)
  if (!isUnchanged(now, asked)) return
  if (!outcome) return showUnanswered(chatId, now)
  end(chatId, now, outcome)
}

function saidByFeed(send: UnansweredSend, feed: ChatFeed | undefined): PromptOutcome | undefined {
  const outcome = outcomeInFeed(send, feed?.facts)
  const isOpen = send.takeBack && outcome && !isFinal(outcome)
  return isOpen ? undefined : outcome
}

async function outcomesOf(chatId: string, [first, ...more]: UnansweredSend[]) {
  if (!first) return {}
  const sends = [first, ...more]
  const ids = sends.map((send) => send.requestId)
  const told = await readPromptOutcomes(first.wsId, chatId, ids).catch(() => ({}))
  if (told) return told
  const feed = feedOf(chatId)
  return Object.fromEntries(sends.map((send) => [send.requestId, saidByFeed(send, feed)]))
}

export async function askOutcomes(chatId: string): Promise<void> {
  const open = openSends(chatId)
  const outcomes: Record<string, PromptOutcome | undefined> = await outcomesOf(chatId, open)
  for (const send of open) settle(chatId, send, outcomes[send.requestId])
}

const isArrived = (send: UnansweredSend, feed: ChatFeed | undefined) =>
  !send.takeBack && outcomeInFeed(send, feed?.facts) !== undefined

export function leaveOpen(chatId: string, requestId: string): void {
  const held = savedSend(chatId, requestId)
  if (!held) return hideUnanswered(chatId, requestId)
  if (isArrived(held, feedOf(chatId))) return void closeSend(chatId, requestId)
  showUnanswered(chatId, saveSend(chatId, { ...held, busy: undefined, again: undefined }))
  void askOutcomes(chatId)
}

export function recallSends(chatId: string): UnansweredSend[] {
  if (chatStore.getState().unanswered[chatId]) return []
  const feed = feedOf(chatId)
  const saved = savedSends(chatId).filter((send) => !flights.has(send.requestId))
  for (const send of saved) if (isArrived(send, feed)) claimSend(chatId, send.requestId)
  const open = saved.filter((send) => !isArrived(send, feed))
  writeUnanswered(
    chatId,
    open.filter((send) => !send.unsent && !send.busy),
  )
  void askOutcomes(chatId)
  return open.filter((send) => send.unsent)
}

function isEnded(send: UnansweredSend, feed: ChatFeed, before: ChatFeed | undefined): boolean {
  const outcome = outcomeInFeed(send, feed.facts)
  const was = outcomeInFeed(send, before?.facts)
  return outcome !== undefined && isFinal(outcome) && outcome.state !== was?.state
}

function followFeed(chatId: string, feed: ChatFeed, before: ChatFeed | undefined): void {
  const open = unansweredOf(chatId)
  for (const send of open) if (isArrived(send, feed)) closeSend(chatId, send.requestId)
  const marked = open.filter((send) => send.takeBack)
  if (marked.some((send) => isEnded(send, feed, before))) void askOutcomes(chatId)
}

function followFeeds({ feeds }: ChatStoreState, prev: ChatStoreState): void {
  if (feeds === prev.feeds) return
  for (const [chatId, feed] of Object.entries(feeds)) {
    if (feed !== prev.feeds[chatId]) followFeed(chatId, feed, prev.feeds[chatId])
  }
}
chatStore.subscribe(followFeeds)
