import type { RowsPage } from '@/features/agent/api/feed/rows-page'
import type { FeedFrame } from '@/features/agent/api/feed/feed-frame'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyReady } from '@/features/agent/stores/fold/fold-live'
import { applyLive, applyRow, emptyFeed, FeedFold } from '@/features/agent/stores/fold/feed-fold'
import { fillFull, prependOlder } from '@/features/agent/stores/feed/older-rows'
import type { LiveFrame } from '@/features/agent/stores/feed/live-frame'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'

function createDrafts() {
  const drafts = new Map<string, FeedFold>()
  const has = (chatId: string) => drafts.has(chatId)
  const of = (chatId: string) => drafts.get(chatId)
  function open(chatId: string, feed: ChatFeed): FeedFold {
    const draft = new FeedFold(feed)
    drafts.set(chatId, draft)
    return draft
  }
  function drop(chatId: string): void {
    drafts.delete(chatId)
  }
  return { has, of, open, drop }
}

const drafts = createDrafts()

function publish(chatId: string, next: ChatFeed) {
  const { feeds } = chatStore.getState()
  if (feeds[chatId] !== next) chatStore.setState({ feeds: { ...feeds, [chatId]: next } })
}

function writeStopping(chatId: string, turnOf: (feed: ChatFeed) => string | null) {
  const feed = chatStore.getState().feeds[chatId]
  if (!feed) return
  const turn = turnOf(feed)
  if (feed.facts.stopping === turn) return
  publish(chatId, { ...feed, facts: { ...feed.facts, stopping: turn } })
}

export function markStopping(chatId: string) {
  writeStopping(chatId, (feed) => feed.facts.running?.turnId ?? null)
}

export function clearStopping(chatId: string) {
  writeStopping(chatId, () => null)
}

export function reachedSeq(chatId: string): number {
  return drafts.of(chatId)?.reached ?? chatStore.getState().feeds[chatId]?.seq ?? 0
}

export function openFeed(chatId: string) {
  if (!chatStore.getState().feeds[chatId]) publish(chatId, emptyFeed())
}

export function showStoredFeed(chatId: string, stored: ChatFeed): boolean {
  const feed = chatStore.getState().feeds[chatId]
  if (!feed || drafts.has(chatId)) return false
  const untouched = feed.seq === 0 && feed.status === 'connecting'
  if (!untouched) return false
  publish(chatId, stored)
  return true
}

export function prependRows(chatId: string, heldFrom: number, page: RowsPage) {
  const feed = chatStore.getState().feeds[chatId]
  if (!feed || drafts.has(chatId)) return false
  const from = page.more ? page.from : 0
  const reachesFurtherBack = feed.from === heldFrom && from < heldFrom
  if (!reachesFurtherBack) return false
  publish(chatId, prependOlder(feed, page.rows, from, page.earlier))
  return true
}

export function fillRow(chatId: string, id: string, row: LedgerRow) {
  const feed = chatStore.getState().feeds[chatId]
  if (feed) publish(chatId, fillFull(feed, id, row))
}

export function awaitFeed(chatId: string) {
  const feed = chatStore.getState().feeds[chatId]
  if (feed) publish(chatId, { ...feed, status: 'connecting', error: undefined })
}

export function noteOlder(chatId: string, older: ChatFeed['older']) {
  const feed = chatStore.getState().feeds[chatId]
  if (feed && feed.older !== older) publish(chatId, { ...feed, older })
}

export function failFeed(chatId: string, error?: string) {
  const feed = chatStore.getState().feeds[chatId]
  if (feed) publish(chatId, { ...feed, status: 'error', error })
}

export function dropFeed(chatId: string) {
  drafts.drop(chatId)
  const { feeds } = chatStore.getState()
  if (!(chatId in feeds)) return
  const { [chatId]: _dropped, ...rest } = feeds
  chatStore.setState({ feeds: rest })
}
forgetWithChat(dropFeed)

export function foldsLive(chatId: string): boolean {
  return chatStore.getState().feeds[chatId]?.status === 'live' && !drafts.has(chatId)
}

export function applyFeedBatch(chatId: string, frames: LiveFrame[]) {
  const feed = chatStore.getState().feeds[chatId]
  if (!feed) return
  let next = feed
  for (const frame of frames) {
    next = frame.type === 'row' ? applyRow(next, frame.row) : applyLive(next, frame.delta)
  }
  publish(chatId, next)
}

export function refoldFeed(chatId: string) {
  drafts.open(chatId, emptyFeed())
}

export function applyFeedFrame(chatId: string, frame: FeedFrame) {
  const feed = chatStore.getState().feeds[chatId] ?? emptyFeed()
  switch (frame.type) {
    case 'row': {
      let draft = drafts.of(chatId)
      if (frame.from) draft = drafts.open(chatId, emptyFeed())
      if (!draft && feed.status !== 'live') draft = drafts.open(chatId, feed)
      if (!draft) return publish(chatId, applyRow(feed, frame.row))
      if (frame.from) draft.startAt(frame.from, frame.earlier)
      draft.apply(frame.row)
      return
    }
    case 'ready': {
      const draft = drafts.of(chatId)?.finish() ?? feed
      drafts.drop(chatId)
      publish(chatId, applyReady(draft, frame.epoch))
      return
    }
    case 'delta':
      if (!drafts.has(chatId) && chatStore.getState().feeds[chatId]) {
        publish(chatId, applyLive(feed, frame.delta))
      }
      return
    case 'resync': {
      const next = (frame.seq ?? 0) < feed.seq ? emptyFeed() : feed
      publish(chatId, next)
      drafts.open(chatId, next)
    }
  }
}
