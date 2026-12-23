import { applyEntityFrame } from '@/core/entities/entity/entity-store'
import {
  holdScope,
  registerScopeKind,
  resubscribe,
  streamOpened,
  watchScope,
} from '@/core/stream/stream'
import type { Frame } from '@/core/frame'
import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'
import type { FeedFrame } from '@/features/agent/api/feed/feed-frame'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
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
import { PAGE_BYTES, openRows } from '@/features/agent/lib/feed-window'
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
import { streamFailureWords } from '@/features/hosts/lib/host-failure-notice'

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

function createFeedRegistry(listen: () => () => void) {
  const attachments = new Map<string, Attachment>()
  const kept = new Map<string, string>()
  const epochs = new Map<string, string>()
  let unlisten = () => {}
  return {
    attachmentOf: (chatId: string) => attachments.get(chatId),
    attached: () => attachments.entries(),
    add(chatId: string, attachment: Attachment): void {
      if (attachments.size === 0) unlisten = listen()
      attachments.set(chatId, attachment)
    },
    remove(chatId: string, attachment: Attachment): void {
      if (attachments.get(chatId) !== attachment) return
      attachments.delete(chatId)
      if (attachments.size === 0) unlisten()
    },
    keep(chatId: string, hostId: string, limit: number): string[] {
      kept.delete(chatId)
      kept.set(chatId, hostId)
      const evicted = [...kept.keys()].slice(0, Math.max(0, kept.size - limit))
      for (const oldest of evicted) kept.delete(oldest)
      return evicted
    },
    unkeep(chatId: string): string | undefined {
      const hostId = kept.get(chatId)
      kept.delete(chatId)
      return hostId
    },
    unkeepHost(hostId: string): string[] {
      const gone = [...kept].filter(([, on]) => on === hostId).map(([chatId]) => chatId)
      for (const chatId of gone) kept.delete(chatId)
      return gone
    },
    epochOf: (hostId: string) => epochs.get(hostId),
    setEpoch(hostId: string, epoch: string): void {
      epochs.set(hostId, epoch)
    },
    forgetEpoch(hostId: string): void {
      epochs.delete(hostId)
    },
  }
}

function listenForHiding(): () => void {
  document.addEventListener('visibilitychange', flushWhenHidden)
  window.addEventListener('pagehide', flushAll)
  return () => {
    document.removeEventListener('visibilitychange', flushWhenHidden)
    window.removeEventListener('pagehide', flushAll)
  }
}

const registry = createFeedRegistry(listenForHiding)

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
  for (const [chatId, attachment] of registry.attached()) {
    flush(chatId, attachment)
    persist(chatId, attachment)
  }
}

function flushWhenHidden() {
  if (document.hidden) flushAll()
}

chatStore.subscribe((state, prev) => {
  for (const [chatId, attachment] of registry.attached()) {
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
  registry.remove(chatId, attachment)
}

function feedFrameOf(hostId: string, f: Frame): FeedFrame | undefined {
  switch (f.t) {
    case ROW:
      return { type: ROW, row: f.row as unknown as LedgerRow, from: f.from }
    case 'synced':
      return { type: 'ready', epoch: registry.epochOf(hostId) ?? '' }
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
  const run = registry.epochOf(attachment.hostId)
  if (run !== undefined && run !== stored.epoch) reconcile(chatId, attachment)
}

function dropKeptOn(hostId: string) {
  for (const chatId of registry.unkeepHost(hostId)) dropFeed(chatId)
}

forgetWithChat((chatId) => {
  registry.unkeep(chatId)
  void forgetChatFeeds(chatId)
})

function changeEpoch(hostId: string, next: string) {
  const was = registry.epochOf(hostId)
  registry.setEpoch(hostId, next)
  if (was !== undefined && was !== next) {
    dropKeptOn(hostId)
    void forgetHostFeeds(hostId)
  }
  for (const [chatId, attachment] of registry.attached()) {
    if (attachment.hostId !== hostId || !attachment.cached) continue
    if (chatStore.getState().feeds[chatId]?.epoch !== next) reconcile(chatId, attachment)
  }
}

function forgetHost(hostId: string) {
  registry.forgetEpoch(hostId)
  dropKeptOn(hostId)
  void forgetHostFeeds(hostId)
}

registerScopeKind('chat', {
  since: (hostId, chatId) => {
    const attachment = registry.attachmentOf(chatId)
    const held = attachment?.hostId === hostId && !attachment.widening
    return (held && chatStore.getState().feeds[chatId]?.seq) || -openWindow()
  },
  bytes: () => PAGE_BYTES,
  epoch: changeEpoch,
  forget: forgetHost,
  frame(hostId, f) {
    if (!('scope' in f)) return
    const chatId = f.scope.slice('chat:'.length)
    const attachment = registry.attachmentOf(chatId)
    if (attachment?.hostId !== hostId) return
    if (f.t === 'entity') return applyEntityFrame(hostId, f)
    onFrame(chatId, attachment, f)
  },
})

export async function loadOlder(chatId: string) {
  const attachment = registry.attachmentOf(chatId)
  const from = chatStore.getState().feeds[chatId]?.from
  if (!attachment || attachment.paging) return
  if (!from || !foldsLive(chatId)) return
  attachment.paging = true
  try {
    const page = await readOlderRows(attachment.hostId, chatId, from)
    const earlier = page.more ? page.from : 0
    if (registry.attachmentOf(chatId) === attachment) prependRows(chatId, from, page.rows, earlier)
  } catch (err) {
    report(err, { action: 'Load older messages' })
  } finally {
    attachment.paging = false
  }
}

export async function showFull(chatId: string, itemId: string) {
  const attachment = registry.attachmentOf(chatId)
  const item = chatStore.getState().feeds[chatId]?.items.get(itemId)
  const seq = item && 'fullSeq' in item ? item.fullSeq : undefined
  if (!attachment || seq === undefined) return
  const row = await readRow(attachment.hostId, chatId, seq)
  const now = chatStore.getState().feeds[chatId]?.items.get(itemId)
  const unchanged = now !== undefined && 'fullSeq' in now && now.fullSeq === seq
  if (registry.attachmentOf(chatId) === attachment && unchanged) fillRow(chatId, itemId, row)
}

function keepOrDrop(chatId: string, hostId: string) {
  registry.unkeep(chatId)
  if (!foldsLive(chatId)) return dropFeed(chatId)
  for (const oldest of registry.keep(chatId, hostId, KEPT_FEEDS)) dropFeed(oldest)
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
  if (registry.attachmentOf(chatId) !== attachment) return
  if (problem) return failFeed(chatId, problem.message)
  release(chatId, attachment)
  dropFeed(chatId)
}

function startAttachment(hostId: string, chatId: string, fresh: Attachment) {
  const scope = scopeOf(chatId)
  const keptOn = registry.unkeep(chatId)
  if (keptOn && keptOn !== hostId) dropFeed(chatId)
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
    if (registry.attachmentOf(chatId) === fresh) letGo = holdScope(hostId, scope)
  }
  const holdAfterStored = (stored: ChatFeed | undefined) => {
    showStored(chatId, fresh, stored)
    hold()
  }
  if (!unseen) hold()
  if (unseen) void loadFeed(hostId, chatId).then(holdAfterStored)
  streamOpened(hostId).catch((err: unknown) => {
    if (registry.attachmentOf(chatId) === fresh) failFeed(chatId, streamFailureWords(hostId, err))
  })
}

function openAttachment(hostId: string, chatId: string): Attachment {
  const fresh = newAttachment(hostId)
  registry.add(chatId, fresh)
  startAttachment(hostId, chatId, fresh)
  return fresh
}

export function attachFeed(hostId: string, chatId: string): () => void {
  const held = registry.attachmentOf(chatId) ?? openAttachment(hostId, chatId)
  held.refs += 1
  let detached = false
  return () => {
    if (detached) return
    detached = true
    held.refs -= 1
    if (held.refs > 0 || registry.attachmentOf(chatId) !== held) return
    flush(chatId, held)
    persist(chatId, held)
    release(chatId, held)
    keepOrDrop(chatId, hostId)
  }
}
