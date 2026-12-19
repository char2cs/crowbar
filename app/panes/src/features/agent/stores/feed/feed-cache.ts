<<<<<<< HEAD:app/panes/src/features/agent/stores/lib/feed-cache.ts
import type { CachedFeedRecord } from '@/lib/persistence/feed/cached-feed-record'
import { commit, getDB } from '@/lib/persistence/idb/idb'
import { WriteQueue } from '@/lib/persistence/idb/write-queue'
import { ItemMap } from '@/features/agent/stores/item/item-map'
import type { CachedFeed } from '@/features/agent/stores/feed/cached-feed'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
=======
import type { CachedFeedRecord } from '@/lib/persistence/feed/cached-feed-record'
import { commit, getDB } from '@/lib/persistence/idb/idb'
import { WriteQueue } from '@/lib/persistence/idb/write-queue'
import { ItemMap } from '@/features/agent/stores/item/item-map'
import type { CachedFeed } from '@/features/agent/stores/feed/cached-feed'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/stores/feed/feed-cache.ts

const FEED_SCHEMA = 2
const MAX_ITEMS = 500
const MAX_CHATS = 100
const STORE = 'chat-feeds'
const LAST_KEY = '￿'

type Rows = CachedFeed['rows']
type FeedCursor = CachedFeed['cursor']

interface Save {
  hostId: string
  chatId: string
  feed: ChatFeed
}

function cutAt(feed: ChatFeed): number {
  const start = Math.max(0, feed.order.length - MAX_ITEMS)
  if (start === 0) return 0
  const at = feed.order.findIndex((id, i) => i >= start && feed.items.get(id)?.kind === 'user')
  return at < 0 ? start : at
}

function keptScopes(feed: ChatFeed, keep: Set<string>): Record<string, string[]> {
  const kept = Object.entries(feed.facts.subagentScopes).flatMap(([scope, card]) =>
    keep.has(card) ? [[scope, feed.scoped[scope] ?? []] as const] : [],
  )
  return Object.fromEntries(kept)
}

function snapshot(feed: ChatFeed): { rows: Rows; cursor: FeedCursor } {
  const order = feed.order.slice(cutAt(feed))
  const listedByFacts = [...feed.facts.shells, ...feed.facts.liveSubagents]
  const keep = new Set([...order, ...listedByFacts])
  const scoped = keptScopes(feed, keep)
  Object.values(scoped).forEach((ids) => ids.forEach((id) => keep.add(id)))
  const items = feed.items.all().filter((item) => keep.has(item.id))
  const trimmed = order.length < feed.order.length
  const first = trimmed ? Math.min(...order.map((id) => feed.items.get(id)?.seq || Infinity)) : 0
  const { liveTail: _t, live: _l, liveN: _n, items: _i, ...held } = feed
  const { status: _s, error: _e, grouping: _g, ...rest } = held
  return {
    rows: { ...rest, order, scoped, items, liveReasoning: null },
    cursor: {
      seq: feed.seq,
      from: trimmed && first !== Infinity ? Math.max(feed.from, first - 1) : feed.from,
      epoch: feed.epoch,
    },
  }
}

function restore(entry: CachedFeed): ChatFeed {
  const { epoch, seq, from } = { ...entry.cursor }
  return {
    ...entry.rows,
    status: 'live',
    epoch,
    seq,
    from,
    items: ItemMap.of(entry.rows.items),
    grouping: 0,
    liveTail: [],
    live: {},
    liveN: {},
  }
}

const isEntry = (entry: CachedFeedRecord): entry is CachedFeed => {
  const e = entry as Partial<CachedFeed>
  return (
    e.schema === FEED_SCHEMA &&
    Array.isArray(e.rows?.order) &&
    Array.isArray(e.rows.items) &&
    typeof e.cursor?.seq === 'number' &&
    typeof e.cursor.epoch === 'string'
  )
}

const key = (hostId: string, chatId: string) => `${hostId}\u0000${chatId}`

const entryOf = ({ hostId, chatId, feed }: Save, savedAt: number): CachedFeed => ({
  hostId,
  chatId,
  schema: FEED_SCHEMA,
  ...snapshot(feed),
  savedAt,
})

const writeTx = async () => (await getDB()).transaction(STORE, 'readwrite')
type FeedTx = Awaited<ReturnType<typeof writeTx>>

async function evictOldest(tx: FeedTx): Promise<void> {
  let excess = (await tx.store.count()) - MAX_CHATS
  for (let at = await tx.store.index('savedAt').openCursor(); at && excess > 0; excess--) {
    await at.delete()
    at = await at.continue()
  }
}

async function writeEntries(entries: CachedFeed[]): Promise<void> {
  const tx = await writeTx()
  const write = async () => {
    await Promise.all(entries.map((entry) => tx.store.put(entry)))
    await evictOldest(tx)
  }
  await commit(tx, write)
}

async function deleteChatEntries(chatId: string): Promise<void> {
  const tx = await writeTx()
  const write = async () => {
    const keys = await tx.store.index('chatId').getAllKeys(chatId)
    await Promise.all(keys.map((k) => tx.store.delete(k)))
  }
  await commit(tx, write)
}

class FeedWrites {
  private readonly pending = new Map<string, Save>()
  private queued = false
  private readonly queue = new WriteQueue()

  save(save: Save): void {
    this.pending.set(key(save.hostId, save.chatId), save)
    if (this.queued) return
    this.queued = true
    queueMicrotask(() => this.flush())
  }

  forget(match: (save: Save) => boolean, job: () => Promise<unknown>): Promise<void> {
    for (const [k, save] of this.pending) if (match(save)) this.pending.delete(k)
    return this.queue.push(job)
  }

  private flush(): void {
    this.queued = false
    void this.queue.push(() => this.drain())
  }

  private async drain(): Promise<void> {
    const batch = [...this.pending.values()]
    this.pending.clear()
    if (batch.length === 0) return
    const savedAt = Date.now()
    await writeEntries(batch.map((save) => entryOf(save, savedAt)))
  }
}

const writes = new FeedWrites()

export function saveFeed(hostId: string, chatId: string, feed: ChatFeed): void {
  writes.save({ hostId, chatId, feed })
}

export async function loadFeed(hostId: string, chatId: string): Promise<ChatFeed | undefined> {
  try {
    const db = await getDB()
    const entry = await db.get(STORE, [hostId, chatId])
    if (!entry) return undefined
    if (isEntry(entry)) return restore(entry)
    await db.delete(STORE, [hostId, chatId])
  } catch {
    return undefined
  }
  return undefined
}

export function forgetFeed(hostId: string, chatId: string): Promise<void> {
  return writes.forget(
    (v) => v.hostId === hostId && v.chatId === chatId,
    async () => (await getDB()).delete(STORE, [hostId, chatId]),
  )
}

export function forgetChatFeeds(chatId: string): Promise<void> {
  return writes.forget(
    (v) => v.chatId === chatId,
    () => deleteChatEntries(chatId),
  )
}

export function forgetHostFeeds(hostId: string): Promise<void> {
  return writes.forget(
    (v) => v.hostId === hostId,
    async () => (await getDB()).delete(STORE, IDBKeyRange.bound([hostId, ''], [hostId, LAST_KEY])),
  )
}
