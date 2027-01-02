import { useEffect, useState } from 'react'
import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import { attachFeed } from '@/features/agent/stores/feed/chat-feed'
import { useFeedHost } from '@/features/hosts/lib/placement/host-resolve-cached'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { liveKey } from '@/features/agent/stores/item/transcript-items'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import { workRows } from '@/features/agent/transcript/lib/layout/work-groups'
import type { DisplayRow } from '@/features/agent/transcript/lib/layout/display-row'

const EMPTY_IDS: string[] = []

export function useChatFeed(chatId: string | undefined) {
  const hostId = useFeedHost(chatId ?? '')
  useEffect(() => (chatId && hostId ? attachFeed(hostId, chatId) : undefined), [chatId, hostId])
}

const feedOf = (feeds: Record<string, ChatFeed>, chatId: string | undefined) =>
  chatId ? feeds[chatId] : undefined

const NO_ROWS: DisplayRow[] = []

interface Grouped {
  order: string[]
  grouping: number
  openTurn: string | null
  before?: EarlierWork
  rows: DisplayRow[]
}

const KEYS = ['order', 'grouping', 'openTurn', 'before'] as const

function rowsMemo() {
  let held: Grouped | undefined
  return (
    order: string[],
    { items, grouping }: ChatFeed,
    openTurn: string | null,
    before?: EarlierWork,
  ) => {
    const key = { order, grouping, openTurn, before }
    const same = held && KEYS.every((part) => held?.[part] === key[part])
    if (held && same) return held.rows
    const rows = workRows(order, items, { openTurn, before }, held?.rows ?? NO_ROWS)
    held = { ...key, rows }
    return rows
  }
}

export function useDisplayRows(chatId: string | undefined): DisplayRow[] {
  const [rowsOf] = useState(rowsMemo)
  return useChatStore((s) => {
    const feed = feedOf(s.feeds, chatId)
    if (!feed) return NO_ROWS
    const { order, liveTail, facts } = feed
    const openTurn = facts.running && liveTail.length === 0 ? facts.running.turnId : null
    return rowsOf(order, feed, openTurn, feed.earlierWork)
  })
}

export function useScopedRows(
  chatId: string,
  { scope, live }: { scope: string; live: boolean },
): DisplayRow[] {
  const [rowsOf] = useState(rowsMemo)
  return useChatStore((s) => {
    const feed = feedOf(s.feeds, chatId)
    if (!feed) return NO_ROWS
    const order = feed.scoped[scope] ?? EMPTY_IDS
    const openTurn = live ? (feed.items.get(order.at(-1) ?? '')?.turnId ?? null) : null
    return rowsOf(order, feed, openTurn)
  })
}

export function useLiveTail(chatId: string | undefined): string[] {
  return useChatStore((s) => feedOf(s.feeds, chatId)?.liveTail ?? EMPTY_IDS)
}

export function useChatItems(chatId: string | undefined): ItemMap | undefined {
  return useChatStore((s) => feedOf(s.feeds, chatId)?.items)
}

export function useChatItem<T extends TranscriptItem = TranscriptItem>(
  chatId: string | undefined,
  id: string,
): T | undefined {
  return useChatStore((s) => feedOf(s.feeds, chatId)?.items.get(id) as T | undefined)
}

export function useLiveText(
  chatId: string | undefined,
  id: string,
  stream: 'answer' | 'reasoning' | 'tool_output' | 'diff',
): string | undefined {
  return useChatStore((s) => feedOf(s.feeds, chatId)?.live[liveKey(stream, id)])
}

export function useLiveReasoning(chatId: string | undefined): string | undefined {
  return useChatStore((s) => {
    const feed = feedOf(s.feeds, chatId)
    return feed?.liveReasoning ? feed.live[feed.liveReasoning] : undefined
  })
}

export function useFeedStatus(chatId: string | undefined): ChatFeed['status'] | undefined {
  return useChatStore((s) => feedOf(s.feeds, chatId)?.status)
}

export function useFeedError(chatId: string | undefined): string | undefined {
  return useChatStore((s) => feedOf(s.feeds, chatId)?.error)
}
