import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'
import { liveKey, textItemId } from '@/features/agent/stores/item/transcript-items'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'

export function fuller(text: string, next: string): string {
  const extendsText = next.length > text.length && next.startsWith(text)
  if (text === '' || extendsText) return next
  return text
}

function leadingStream(item: Pick<TextItem, 'chunks' | 'finalIndex'>) {
  let stream = ''
  let index = 0
  while (index in item.chunks) {
    stream += item.chunks[index]
    if (index === item.finalIndex) return { stream, final: true }
    index++
  }
  return { stream, final: false }
}

export const streamedWhole = (item: Pick<TextItem, 'chunks' | 'finalIndex'>) =>
  leadingStream(item).final

export function textOf(item: Pick<TextItem, 'chunks' | 'finalIndex' | 'complete'>): {
  text: string
  settled: boolean
} {
  const { stream, final } = leadingStream(item)
  const complete = item.complete ?? ''
  if (final) return { text: fuller(stream, complete), settled: true }
  if (item.complete !== undefined) return { text: fuller(complete, stream), settled: true }
  const present = Object.keys(item.chunks)
    .map(Number)
    .sort((a, b) => a - b)
    .map((i) => item.chunks[i])
    .join('')
  return { text: present, settled: false }
}

const LIVE = 'live'

function liveItem(feed: ChatFeed, delta: FeedDelta): ChatFeed {
  if (delta.stream !== 'answer' || delta.scope) return feed
  const id = textItemId(delta.turnId, delta.id)
  if (feed.items.has(id)) return feed
  const item: TextItem = {
    kind: 'text',
    id,
    seq: 0,
    turnId: delta.turnId,
    at: '',
    messageId: delta.id,
    chunks: {},
    text: '',
    settled: false,
    phase: '',
  }
  const items = feed.items.edit()
  items.set(item)
  return { ...feed, items: items.finish(), liveTail: [...feed.liveTail, id] }
}

export function applyDelta(feed: ChatFeed, delta: FeedDelta): ChatFeed {
  const key = liveKey(delta.stream, delta.id)
  const last = feed.liveN[key] ?? 0
  if (!delta.replace && delta.n !== last + 1) return feed
  const text = delta.replace ? delta.text : (feed.live[key] ?? '') + delta.text
  const next: ChatFeed = {
    ...feed,
    live: { ...feed.live, [key]: text },
    liveN: { ...feed.liveN, [key]: delta.n },
  }
  const startsReasoning = delta.stream === 'reasoning' && !delta.scope
  if (startsReasoning && feed.liveReasoning !== key) next.liveReasoning = key
  return liveItem(next, delta)
}

export function applyReady(feed: ChatFeed, epoch: string): ChatFeed {
  if (feed.epoch === epoch) return feed.status === LIVE ? feed : { ...feed, status: LIVE }
  if (feed.epoch === '') return { ...feed, epoch, status: LIVE }
  const items = feed.items.edit()
  for (const id of feed.liveTail) items.delete(id)
  return {
    ...feed,
    epoch,
    status: LIVE,
    items: items.finish(),
    liveTail: [],
    live: {},
    liveN: {},
    liveReasoning: null,
  }
}
