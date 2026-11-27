import { useEffect, useState } from 'react'
import { attachFeed } from '@/features/agent/stores/chat-feed'
import { useFeedHost } from '@/features/hosts/lib/host-resolve-cached'
import { useChatStore } from '@/features/agent/stores/chat-store'
import {
  liveKey,
  type ChatFeed,
  type TranscriptItem,
} from '@/features/agent/stores/lib/transcript-items'
import type { ItemMap } from '@/features/agent/stores/lib/item-map'
import { workRows } from '@/features/agent/transcript/lib/work-groups'
import type { DisplayRow } from '@/features/agent/transcript/lib/display-row'

const EMPTY_IDS: string[] = []

export function useChatFeed(chatId: string | undefined) {
  const hostId = useFeedHost(chatId ?? '')
  useEffect(() => (chatId && hostId ? attachFeed(hostId, chatId) : undefined), [chatId, hostId])
}

const feedOf = (feeds: Record<string, ChatFeed>, chatId: string | undefined) =>
  chatId ? feeds[chatId] : undefined

const NO_ROWS: DisplayRow[] = []

const grouped = new WeakMap<
  ItemMap,
  { order: string[]; openTurn: string | null; rows: DisplayRow[] }
>()

function groupedOnce(
  order: string[],
  items: ItemMap,
  openTurn: string | null,
  prev?: DisplayRow[],
): DisplayRow[] {
  const held = grouped.get(items)
  if (held?.order === order && held.openTurn === openTurn) return held.rows
  const rows = workRows(order, items, openTurn, prev)
  grouped.set(items, { order, openTurn, rows })
  return rows
}

function rowsMemo(group = workRows) {
  let seen: [string[], ItemMap, string | null] | undefined
  let rows = NO_ROWS
  return (order: string[], items: ItemMap, openTurn: string | null): DisplayRow[] => {
    const same = seen?.[0] === order && seen[1] === items && seen[2] === openTurn
    if (same) return rows
    seen = [order, items, openTurn]
    rows = group(order, items, openTurn, rows)
    return rows
  }
}

export function useDisplayRows(chatId: string | undefined): DisplayRow[] {
  const [rowsOf] = useState(() => rowsMemo(groupedOnce))
  return useChatStore((s) => {
    const feed = feedOf(s.feeds, chatId)
    if (!feed) return NO_ROWS
    const { order, items, liveTail, facts } = feed
    const openTurn = facts.running && liveTail.length === 0 ? facts.running.turnId : null
    return rowsOf(order, items, openTurn)
  })
}

export function useScopedRows(
  chatId: string,
  { scope, live }: { scope: string; live: boolean },
): DisplayRow[] {
  const [rowsOf] = useState(() => rowsMemo())
  return useChatStore((s) => {
    const feed = feedOf(s.feeds, chatId)
    if (!feed) return NO_ROWS
    const order = feed.scoped[scope] ?? EMPTY_IDS
    const openTurn = live ? (feed.items.get(order.at(-1) ?? '')?.turnId ?? null) : null
    return rowsOf(order, feed.items, openTurn)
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
