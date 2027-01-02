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
  awaitFeed,
  dropFeed,
  failFeed,
  fillRow,
  foldsLive,
  noteOlder,
  openFeed,
  prependRows,
  reachedSeq,
  refoldFeed,
  showStoredFeed,
} from '@/features/agent/stores/feed/feed-folds'
import type { LiveFrame } from '@/features/agent/stores/feed/live-frame'
import { PAGE_BYTES, openRows } from '@/features/agent/lib/feed-window'
import { readOlderRows, readRow } from '@/features/agent/api/feed/chat-rows-reads'
import { reportBackground } from '@/lib/errors/report'
import type { Problem } from '@/lib/errors/problem/problem'
import {
  forgetChatFeeds,
  forgetFeed,
  forgetHostFeeds,
  loadFeed,
  saveFeed,
} from '@/features/agent/stores/feed/feed-cache'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import { askOutcomes } from '@/features/agent/stores/sending/unanswered/settling'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import { streamFailureWords } from '@/features/hosts/lib/host-failure-notice'

interface Attachment {
  hostId: string
  refs: number
  release: () => void
  hold: () => void
  pending: LiveFrame[]
  frame: number | null
  reasked: boolean
  stalledAt: number | null
  paging: boolean
  cached: boolean
}

const openWindow = () => openRows(typeof window === 'undefined' ? 0 : window.innerHeight)

const KEPT_FEEDS = 8
const ROW = 'row'
const RESYNC = 'resync'

function createAttachments(listen: () => () => void) {
  const attachments = new Map<string, Attachment>()
  let unlisten = () => {}
  const of = (chatId: string) => attachments.get(chatId)
  const entries = () => attachments.entries()
  function add(chatId: string, attachment: Attachment): void {
    if (attachments.size === 0) unlisten = listen()
    attachments.set(chatId, attachment)
  }
  function remove(chatId: string, attachment: Attachment): void {
    if (attachments.get(chatId) !== attachment) return
    attachments.delete(chatId)
    if (attachments.size === 0) unlisten()
  }
  return { of, entries, add, remove }
}

function createKeptFeeds() {
  const kept = new Map<string, string>()
  function keep(chatId: string, hostId: string, limit: number): string[] {
    kept.delete(chatId)
    kept.set(chatId, hostId)
    const evicted = [...kept.keys()].slice(0, Math.max(0, kept.size - limit))
    for (const oldest of evicted) kept.delete(oldest)
    return evicted
  }
  function release(chatId: string): string | undefined {
    const hostId = kept.get(chatId)
    kept.delete(chatId)
    return hostId
  }
  function releaseHost(hostId: string): string[] {
    const gone = [...kept].flatMap(([chatId, on]) => (on === hostId ? [chatId] : []))
    for (const chatId of gone) kept.delete(chatId)
    return gone
  }
  return { keep, release, releaseHost }
}

function createEpochs() {
  const epochs = new Map<string, string>()
  const of = (hostId: string) => epochs.get(hostId)
  function set(hostId: string, epoch: string): void {
    epochs.set(hostId, epoch)
  }
  function forget(hostId: string): void {
    epochs.delete(hostId)
  }
  return { of, set, forget }
}

function listenForHiding(): () => void {
  document.addEventListener('visibilitychange', flushWhenHidden)
  window.addEventListener('pagehide', flushAll)
  return () => {
    document.removeEventListener('visibilitychange', flushWhenHidden)
    window.removeEventListener('pagehide', flushAll)
  }
}

const attachments = createAttachments(listenForHiding)
const kept = createKeptFeeds()
const epochs = createEpochs()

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
  if (feed?.status === 'live' && !attachment.cached) saveFeed(attachment.hostId, chatId, feed)
}

function flushAll() {
  for (const [chatId, attachment] of attachments.entries()) {
    flush(chatId, attachment)
    persist(chatId, attachment)
  }
}

function flushWhenHidden() {
  if (document.hidden) flushAll()
}

chatStore.subscribe((state, prev) => {
  for (const [chatId, attachment] of attachments.entries()) {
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
  attachments.remove(chatId, attachment)
}

function feedFrameOf(hostId: string, f: Frame): FeedFrame | undefined {
  switch (f.t) {
    case ROW:
      return { type: ROW, row: f.row as unknown as LedgerRow, from: f.from, earlier: f.earlier }
    case 'synced':
      return { type: 'ready', epoch: epochs.of(hostId) ?? '' }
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
  checkHead(chatId, attachment, f.seq)
  persist(chatId, attachment)
}

function checkHead(chatId: string, attachment: Attachment, head: number | undefined) {
  const seq = chatStore.getState().feeds[chatId]?.seq
  const aligned = head === undefined || seq === undefined || head === seq
  if (aligned) {
    attachment.reasked = false
    attachment.cached = false
    attachment.stalledAt = null
    return
  }
  if (attachment.cached) return reconcileAndAsk(chatId, attachment)
  if (attachment.reasked) return failFeed(chatId, 'This chat’s history did not line up')
  attachment.reasked = true
  resubscribe(attachment.hostId, scopeOf(chatId))
}

function reconcile(chatId: string, attachment: Attachment) {
  attachment.cached = false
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
  const run = epochs.of(attachment.hostId)
  if (run !== undefined && run !== stored.epoch) reconcile(chatId, attachment)
}

function dropKeptOn(hostId: string) {
  for (const chatId of kept.releaseHost(hostId)) dropFeed(chatId)
}

forgetWithChat((chatId) => {
  kept.release(chatId)
  void forgetChatFeeds(chatId)
})

function changeEpoch(hostId: string, next: string) {
  const was = epochs.of(hostId)
  epochs.set(hostId, next)
  if (was !== undefined && was !== next) {
    dropKeptOn(hostId)
    void forgetHostFeeds(hostId)
  }
  for (const [chatId, attachment] of attachments.entries()) {
    if (attachment.hostId !== hostId || !attachment.cached) continue
    if (chatStore.getState().feeds[chatId]?.epoch !== next) reconcile(chatId, attachment)
  }
}

function forgetHost(hostId: string) {
  epochs.forget(hostId)
  dropKeptOn(hostId)
  void forgetHostFeeds(hostId)
}

registerScopeKind('chat', {
  since: (hostId, chatId) => {
    const attachment = attachments.of(chatId)
    return (attachment?.hostId === hostId && reachedSeq(chatId)) || -openWindow()
  },
  bytes: () => PAGE_BYTES,
  epoch: changeEpoch,
  forget: forgetHost,
  frame(hostId, f) {
    if (!('scope' in f)) return
    const chatId = f.scope.slice('chat:'.length)
    const attachment = attachments.of(chatId)
    if (attachment?.hostId !== hostId) return
    if (f.t === 'entity') return applyEntityFrame(hostId, f)
    onFrame(chatId, attachment, f)
  },
})

export async function loadOlder(chatId: string) {
  const attachment = attachments.of(chatId)
  const from = chatStore.getState().feeds[chatId]?.from
  if (!attachment || attachment.paging) return
  if (!from || !foldsLive(chatId)) return
  attachment.paging = true
  noteOlder(chatId, undefined)
  try {
    const page = await readOlderRows(attachment.hostId, chatId, from)
    if (attachments.of(chatId) === attachment) prependRows(chatId, from, page)
  } catch (err) {
    reportBackground(err, { action: 'Load older messages' })
    if (attachments.of(chatId) === attachment) noteOlder(chatId, 'missing')
  } finally {
    attachment.paging = false
  }
}

export async function showFull(chatId: string, itemId: string, beforeDrawn: (() => void) | null) {
  const attachment = attachments.of(chatId)
  const item = chatStore.getState().feeds[chatId]?.items.get(itemId)
  const seq = item && 'fullSeq' in item ? item.fullSeq : undefined
  if (!attachment || seq === undefined) return
  const row = await readRow(attachment.hostId, chatId, seq)
  const now = chatStore.getState().feeds[chatId]?.items.get(itemId)
  const unchanged = now !== undefined && 'fullSeq' in now && now.fullSeq === seq
  if (attachments.of(chatId) !== attachment || !unchanged) return
  beforeDrawn?.()
  fillRow(chatId, itemId, row)
}

function keepOrDrop(chatId: string, hostId: string) {
  kept.release(chatId)
  if (!foldsLive(chatId)) return dropFeed(chatId)
  for (const oldest of kept.keep(chatId, hostId, KEPT_FEEDS)) dropFeed(oldest)
}

function newAttachment(hostId: string): Attachment {
  return {
    hostId,
    refs: 0,
    release: () => {},
    hold: () => {},
    pending: [],
    frame: null,
    reasked: false,
    stalledAt: null,
    paging: false,
    cached: false,
  }
}

function refuse(chatId: string, attachment: Attachment, problem: Problem | undefined) {
  if (attachments.of(chatId) !== attachment) return
  if (problem) return failFeed(chatId, problem.message)
  release(chatId, attachment)
  dropFeed(chatId)
}

const isWaiting = (chatId: string) => chatStore.getState().feeds[chatId]?.status === 'connecting'

function followOpening(chatId: string, attachment: Attachment) {
  streamOpened(attachment.hostId).catch((err: unknown) => {
    if (attachments.of(chatId) !== attachment) return
    failFeed(chatId, streamFailureWords(attachment.hostId, err))
  })
}

function answerCut(chatId: string, attachment: Attachment) {
  if (!isWaiting(chatId)) return
  const reached = reachedSeq(chatId)
  if (reached === attachment.stalledAt) return failFeed(chatId)
  attachment.stalledAt = reached
  followOpening(chatId, attachment)
}

export function retryFeed(chatId: string) {
  const attachment = attachments.of(chatId)
  if (!attachment) return
  if (attachment.reasked) refoldFeed(chatId)
  attachment.reasked = false
  attachment.stalledAt = null
  awaitFeed(chatId)
  attachment.hold()
  followOpening(chatId, attachment)
}

function startAttachment(hostId: string, chatId: string, fresh: Attachment) {
  const scope = scopeOf(chatId)
  const keptOn = kept.release(chatId)
  if (keptOn && keptOn !== hostId) dropFeed(chatId)
  const unseen = !chatStore.getState().feeds[chatId]
  const stopWatch = watchScope(hostId, scope, {
    refused: (problem) => refuse(chatId, fresh, problem),
    failed: () => answerCut(chatId, fresh),
    synced: () => void askOutcomes(chatId),
  })
  let letGo = () => {}
  fresh.release = () => {
    stopWatch()
    letGo()
  }
  const hold = () => {
    if (attachments.of(chatId) !== fresh) return
    letGo()
    letGo = holdScope(hostId, scope)
  }
  fresh.hold = hold
  const begin = (stored?: ChatFeed) => {
    if (attachments.of(chatId) !== fresh) return
    openFeed(chatId)
    showStored(chatId, fresh, stored)
    hold()
    followOpening(chatId, fresh)
  }
  if (!unseen) return begin()
  void loadFeed(hostId, chatId).then(begin)
}

function openAttachment(hostId: string, chatId: string): Attachment {
  const fresh = newAttachment(hostId)
  attachments.add(chatId, fresh)
  startAttachment(hostId, chatId, fresh)
  return fresh
}

export function attachFeed(hostId: string, chatId: string): () => void {
  const held = attachments.of(chatId) ?? openAttachment(hostId, chatId)
  held.refs += 1
  let detached = false
  return () => {
    if (detached) return
    detached = true
    held.refs -= 1
    if (held.refs > 0 || attachments.of(chatId) !== held) return
    flush(chatId, held)
    persist(chatId, held)
    release(chatId, held)
    keepOrDrop(chatId, hostId)
  }
}
