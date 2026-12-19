import { applyEntityFrame } from '@/core/entities/entity/entity-store'
import {
  holdScope,
  registerScopeKind,
  resubscribe,
  streamOpened,
  watchScope,
} from '@/core/stream/stream'
<<<<<<< HEAD:app/panes/src/features/agent/stores/chat-feed.ts
import type { Frame } from '@/core/stream/frame/frame'
import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'
import type { FeedFrame } from '@/features/agent/api/feed/feed-frame'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
=======
import type { Frame } from '@/core/stream/frame/frame'
import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'
import type { FeedFrame } from '@/features/agent/api/feed/feed-frame'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/stores/feed/chat-feed.ts
import { chatStore } from '@/features/agent/stores/chat-store'
import {
  applyFeedBatch,
  applyFeedFrame,
  dropFeed,
  failFeed,
  fillRow,
  foldsLive,
  openFeed,
  prependRows,
  refoldFeed,
  showStoredFeed,
} from '@/features/agent/stores/feed/feed-folds'
import type { LiveFrame } from '@/features/agent/stores/feed/live-frame'
import { PAGE_BYTES, openRows } from '@/features/agent/lib/turn/feed-window'
import { readOlderRows, readRow } from '@/features/agent/api/feed/chat-rows-reads'
import { report } from '@/lib/errors/report'
import type { Problem } from '@/lib/errors/problem/problem'
import {
  forgetChatFeeds,
  forgetFeed,
  forgetHostFeeds,
  loadFeed,
  saveFeed,
} from '@/features/agent/stores/feed/feed-cache'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import { streamFailureWords } from '@/features/hosts/lib/failure/host-failure-notice'

interface Attachment {
  hostId: string
  refs: number
  release: () => void
  pending: LiveFrame[]
  frame: number | null
  reasked: boolean
  widening: boolean
  paging: boolean
  cached: boolean
}

const openWindow = () => openRows(typeof window === 'undefined' ? 0 : window.innerHeight)

const KEPT_FEEDS = 8
const ROW = 'row'
const RESYNC = 'resync'

const attachments = new Map<string, Attachment>()
const kept = new Map<string, string>()
const epochs = new Map<string, string>()

const scopeOf = (chatId: string) => `chat:${chatId}`

function flush(chatId: string, attachment: Attachment) {
  if (attachment.frame !== null) cancelAnimationFrame(attachment.frame)
  attachment.frame = null
  if (attachment.pending.length === 0) return
  const frames = attachment.pending
  attachment.pending = []
  applyFeedBatch(chatId, frames)
}

function persist(chatId: string, attachment: Attachment) {
  const feed = chatStore.getState().feeds[chatId]
  const worthSaving = feed?.status === 'live' && feed.seq > 0
  if (worthSaving && !attachment.cached) saveFeed(attachment.hostId, chatId, feed)
}

function flushAll() {
  for (const [chatId, attachment] of attachments) {
    flush(chatId, attachment)
    persist(chatId, attachment)
  }
}

function flushWhenHidden() {
  if (document.hidden) flushAll()
}

if (typeof document !== 'undefined') {
  document.addEventListener('visibilitychange', flushWhenHidden)
  window.addEventListener('pagehide', flushAll)
}

chatStore.subscribe((state, prev) => {
  for (const [chatId, attachment] of attachments) {
    const next = state.feeds[chatId]
    const before = prev.feeds[chatId]
    if (!next || next === before) continue
    if (next.facts.running) continue
    if (next.seq !== before?.seq || next.items !== before.items) persist(chatId, attachment)
  }
})

function release(chatId: string, attachment: Attachment) {
  if (attachment.frame !== null) cancelAnimationFrame(attachment.frame)
  attachment.release()
  if (attachments.get(chatId) === attachment) attachments.delete(chatId)
}

function feedFrameOf(hostId: string, f: Frame): FeedFrame | undefined {
  switch (f.t) {
    case ROW:
      return { type: ROW, row: f.row as unknown as LedgerRow, from: f.from }
    case 'synced':
      return { type: 'ready', epoch: epochs.get(hostId) ?? '' }
    case 'closed':
      return f.reason === RESYNC ? { type: RESYNC, seq: f.seq } : undefined
  }
  return undefined
}

function liveFrameOf(chatId: string, f: Frame): LiveFrame | undefined {
  if (f.t === 'delta') return { type: 'delta', delta: f.delta as unknown as FeedDelta }
  if (f.t !== ROW || f.from !== undefined) return undefined
  if (!foldsLive(chatId)) return undefined
  return { type: ROW, row: f.row as unknown as LedgerRow }
}

function queueLive(chatId: string, attachment: Attachment, live: LiveFrame) {
  attachment.pending.push(live)
  attachment.frame ??= requestAnimationFrame(() => {
    attachment.frame = null
    flush(chatId, attachment)
  })
}

function onFrame(chatId: string, attachment: Attachment, f: Frame) {
  const resyncing = f.t === 'closed' && f.reason === RESYNC
  if (attachment.cached && resyncing) return reconcile(chatId, attachment)
  const live = liveFrameOf(chatId, f)
  if (live && !document.hidden) {
    queueLive(chatId, attachment, live)
    return
  }
  flush(chatId, attachment)
  const frame = live ?? feedFrameOf(attachment.hostId, f)
  if (frame) applyFeedFrame(chatId, frame)
  if (f.t !== 'synced') return
  attachment.widening = false
  checkHead(chatId, attachment, f.seq)
  persist(chatId, attachment)
}

function checkHead(chatId: string, attachment: Attachment, head: number | undefined) {
  const seq = chatStore.getState().feeds[chatId]?.seq
  const aligned = head === undefined || seq === undefined || head === seq
  if (aligned) {
    attachment.reasked = false
    attachment.cached = false
    return
  }
  if (attachment.cached) return reconcileAndAsk(chatId, attachment)
  if (attachment.reasked) return failFeed(chatId, 'This chat’s history did not line up')
  attachment.reasked = true
  resubscribe(attachment.hostId, scopeOf(chatId))
}

function reconcile(chatId: string, attachment: Attachment) {
  attachment.cached = false
  attachment.widening = true
  void forgetFeed(attachment.hostId, chatId)
  refoldFeed(chatId)
}

function reconcileAndAsk(chatId: string, attachment: Attachment) {
  reconcile(chatId, attachment)
  resubscribe(attachment.hostId, scopeOf(chatId))
}

function showStored(chatId: string, attachment: Attachment, stored: ChatFeed | undefined) {
  if (!stored || !showStoredFeed(chatId, stored)) return
  attachment.cached = true
  const run = epochs.get(attachment.hostId)
  if (run !== undefined && run !== stored.epoch) reconcile(chatId, attachment)
}

function dropKeptOn(hostId: string) {
  for (const [chatId, on] of kept) {
    if (on !== hostId) continue
    kept.delete(chatId)
    dropFeed(chatId)
  }
}

forgetWithChat((chatId) => {
  kept.delete(chatId)
  void forgetChatFeeds(chatId)
})

function changeEpoch(hostId: string, next: string) {
  const was = epochs.get(hostId)
  epochs.set(hostId, next)
  if (was !== undefined && was !== next) {
    dropKeptOn(hostId)
    void forgetHostFeeds(hostId)
  }
  for (const [chatId, attachment] of attachments) {
    if (attachment.hostId !== hostId || !attachment.cached) continue
    if (chatStore.getState().feeds[chatId]?.epoch !== next) reconcile(chatId, attachment)
  }
}

function forgetHost(hostId: string) {
  epochs.delete(hostId)
  dropKeptOn(hostId)
  void forgetHostFeeds(hostId)
}

registerScopeKind('chat', {
  since: (hostId, chatId) => {
    const attachment = attachments.get(chatId)
    const held = attachment?.hostId === hostId && !attachment.widening
    return (held && chatStore.getState().feeds[chatId]?.seq) || -openWindow()
  },
  bytes: () => PAGE_BYTES,
  epoch: changeEpoch,
  forget: forgetHost,
  frame(hostId, f) {
    if (!('scope' in f)) return
    const chatId = f.scope.slice('chat:'.length)
    const attachment = attachments.get(chatId)
    if (attachment?.hostId !== hostId) return
    if (f.t === 'entity') return applyEntityFrame(hostId, f)
    onFrame(chatId, attachment, f)
  },
})

export async function loadOlder(chatId: string) {
  const attachment = attachments.get(chatId)
  const from = chatStore.getState().feeds[chatId]?.from
  if (!attachment || attachment.paging) return
  if (!from || !foldsLive(chatId)) return
  attachment.paging = true
  try {
    const page = await readOlderRows(attachment.hostId, chatId, from)
    const earlier = page.more ? page.from : 0
    if (attachments.get(chatId) === attachment) prependRows(chatId, from, page.rows, earlier)
  } catch (err) {
    report(err, { action: 'Load older messages' })
  } finally {
    attachment.paging = false
  }
}

export async function showFull(chatId: string, itemId: string) {
  const attachment = attachments.get(chatId)
  const item = chatStore.getState().feeds[chatId]?.items.get(itemId)
  const seq = item && 'fullSeq' in item ? item.fullSeq : undefined
  if (!attachment || seq === undefined) return
  const row = await readRow(attachment.hostId, chatId, seq)
  const now = chatStore.getState().feeds[chatId]?.items.get(itemId)
  const unchanged = now !== undefined && 'fullSeq' in now && now.fullSeq === seq
  if (attachments.get(chatId) === attachment && unchanged) fillRow(chatId, itemId, row)
}

function keepOrDrop(chatId: string, hostId: string) {
  kept.delete(chatId)
  if (!foldsLive(chatId)) return dropFeed(chatId)
  kept.set(chatId, hostId)
  for (const [oldest] of kept) {
    if (kept.size <= KEPT_FEEDS) break
    kept.delete(oldest)
    dropFeed(oldest)
  }
}

function newAttachment(hostId: string): Attachment {
  return {
    hostId,
    refs: 0,
    release: () => {},
    pending: [],
    frame: null,
    reasked: false,
    widening: false,
    paging: false,
    cached: false,
  }
}

function refuse(chatId: string, attachment: Attachment, problem: Problem | undefined) {
  if (attachments.get(chatId) !== attachment) return
  if (problem) return failFeed(chatId, problem.message)
  release(chatId, attachment)
  dropFeed(chatId)
}

function startAttachment(hostId: string, chatId: string, fresh: Attachment) {
  const scope = scopeOf(chatId)
  const keptOn = kept.get(chatId)
  if (keptOn && keptOn !== hostId) dropFeed(chatId)
  kept.delete(chatId)
  const unseen = !chatStore.getState().feeds[chatId]
  openFeed(chatId)
  const stopWatch = watchScope(hostId, scope, {
    refused: (problem) => refuse(chatId, fresh, problem),
  })
  let letGo = () => {}
  fresh.release = () => {
    stopWatch()
    letGo()
  }
  const hold = () => {
    if (attachments.get(chatId) === fresh) letGo = holdScope(hostId, scope)
  }
  const holdAfterStored = (stored: ChatFeed | undefined) => {
    showStored(chatId, fresh, stored)
    hold()
  }
  if (!unseen) hold()
  if (unseen) void loadFeed(hostId, chatId).then(holdAfterStored)
  streamOpened(hostId).catch((err: unknown) => {
    if (attachments.get(chatId) === fresh) failFeed(chatId, streamFailureWords(hostId, err))
  })
}

function openAttachment(hostId: string, chatId: string): Attachment {
  const fresh = newAttachment(hostId)
  attachments.set(chatId, fresh)
  startAttachment(hostId, chatId, fresh)
  return fresh
}

export function attachFeed(hostId: string, chatId: string): () => void {
  const held = attachments.get(chatId) ?? openAttachment(hostId, chatId)
  held.refs += 1
  let detached = false
  return () => {
    if (detached) return
    detached = true
    held.refs -= 1
    if (held.refs > 0 || attachments.get(chatId) !== held) return
    flush(chatId, held)
    persist(chatId, held)
    release(chatId, held)
    keepOrDrop(chatId, hostId)
  }
}
