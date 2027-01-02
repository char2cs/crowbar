import { useCallback, useMemo, useRef } from 'react'
import {
  useChatItems,
  useDisplayRows,
  useLiveTail,
} from '@/features/agent/hooks/chat/use-chat-feed'
import { useFollowingSend } from '@/features/agent/hooks/chat/use-following-send'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import { openingPrompt } from '@/features/agent/stores/outbox/outbox'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'
import { placesOf, samePlace } from '@/features/agent/transcript/lib/layout/row-places'
import type { RowPlace } from '@/features/agent/transcript/rows/row-place'
import { isPhone } from '@/lib/shell/platform'

export const NO_OUTBOX: OutboxItem[] = []

type ItemOf = (id: string) => TranscriptItem | undefined

interface RowsQuery {
  chatId: string
  working: boolean
}

interface PlacesQuery extends RowsQuery {
  rows: string[]
  itemOf: ItemOf
}

interface UnsentQuery {
  outbox: OutboxItem[]
  opening: string | undefined
  following: string[]
  items: ItemMap | undefined
}

const asUser = (item: OutboxItem): UserItem => ({
  kind: 'user',
  id: `p:${item.requestId}`,
  seq: 0,
  at: '',
  text: item.text,
  origin: 'crowbar',
  requestId: item.requestId,
})

function unsentUsers({ outbox, opening, following, items }: UnsentQuery): Map<string, UserItem> {
  const byId = new Map<string, UserItem>()
  const next = new Set([opening, ...following])
  for (const item of outbox) {
    const onItsWay = item.state === 'sending' || next.has(item.requestId)
    const user = asUser(item)
    if (onItsWay && !items?.has(user.id)) byId.set(user.id, user)
  }
  return byId
}

function useUnsent(chatId: string, items: ItemMap | undefined): Map<string, UserItem> {
  const outbox = useChatStore((s) => s.outbox[chatId] ?? NO_OUTBOX)
  const opening = useChatStore((s) => openingPrompt(s.outbox[chatId], s.feeds[chatId])?.requestId)
  const following = useFollowingSend(chatId)
  return useMemo(
    () => unsentUsers({ outbox, opening, following, items }),
    [outbox, opening, following, items],
  )
}

const keepOrTake = (prev: RowPlace | undefined, place: RowPlace) =>
  prev && samePlace(prev, place) ? prev : place

function reusedPlaces(next: Map<string, RowPlace>, cached: Map<string, RowPlace>) {
  return new Map([...next].map(([id, place]) => [id, keepOrTake(cached.get(id), place)]))
}

function useRowPlaces({ chatId, rows, itemOf, working }: PlacesQuery): Map<string, RowPlace> {
  const fromStart = useChatStore((s) => !s.feeds[chatId]?.from) && !isPhone()
  const cache = useRef(new Map<string, RowPlace>())
  return useMemo(() => {
    const next = placesOf({ ids: rows, itemOf, working, fromStart })
    cache.current = reusedPlaces(next, cache.current)
    return cache.current
  }, [rows, itemOf, working, fromStart])
}

export function useTranscriptRows({ chatId, working }: RowsQuery) {
  const display = useDisplayRows(chatId)
  const liveTail = useLiveTail(chatId)
  const items = useChatItems(chatId)
  const unsent = useUnsent(chatId, items)
  const order = useMemo(() => display.flatMap((row) => (row.open ? [] : [row.id])), [display])
  const groups = useMemo(
    () => new Map(display.flatMap((row) => (row.members ? [[row.id, row]] : []))),
    [display],
  )
  const rows = useMemo(
    () => (liveTail.length + unsent.size > 0 ? [...order, ...liveTail, ...unsent.keys()] : order),
    [order, liveTail, unsent],
  )
  const itemOf = useCallback((id: string) => items?.get(id) ?? unsent.get(id), [items, unsent])
  const places = useRowPlaces({ chatId, rows, itemOf, working })
  return { display, rows, groups, places, itemOf, items }
}
