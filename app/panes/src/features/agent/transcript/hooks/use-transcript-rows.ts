import { useCallback, useMemo, useRef } from 'react'
import {
  useChatItems,
  useDisplayRows,
  useLiveTail,
} from '@/features/agent/hooks/chat/use-chat-feed'
import { useInFlight } from '@/features/agent/hooks/chat/use-in-flight'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'
import { usePartedRows } from '@/features/agent/transcript/hooks/use-parted-rows'
import { placesOf, samePlace } from '@/features/agent/transcript/lib/layout/row-places'
import type { RowPlace } from '@/features/agent/transcript/rows/row-place'
import { isPhone } from '@/lib/shell/platform'

type ItemOf = (id: string) => TranscriptItem | undefined

interface RowsQuery {
  chatId: string
  working: boolean
}

interface PlacesQuery extends RowsQuery {
  rows: string[]
  itemOf: ItemOf
}

const asUser = (item: SendingItem): UserItem => ({
  kind: 'user',
  id: `p:${item.requestId}`,
  seq: 0,
  at: '',
  text: item.text,
  origin: 'crowbar',
  requestId: item.requestId,
})

function unsentUsers(sending: SendingItem[], items: ItemMap | undefined): Map<string, UserItem> {
  const users = sending.map(asUser)
  return new Map(users.flatMap((user) => (items?.has(user.id) ? [] : [[user.id, user]])))
}

function useUnsent(chatId: string, items: ItemMap | undefined): Map<string, UserItem> {
  const { rows } = useInFlight(chatId)
  return useMemo(() => unsentUsers(rows, items), [rows, items])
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
  const parted = usePartedRows(order, items)
  const groups = useMemo(
    () => new Map(display.flatMap((row) => (row.members ? [[row.id, row]] : []))),
    [display],
  )
  const rows = useMemo(
    () =>
      liveTail.length + unsent.size > 0
        ? [...parted.rows, ...liveTail, ...unsent.keys()]
        : parted.rows,
    [parted.rows, liveTail, unsent],
  )
  const { parts } = parted
  const itemOf = useCallback(
    (id: string) => parts.get(id)?.item ?? items?.get(id) ?? unsent.get(id),
    [parts, items, unsent],
  )
  const places = useRowPlaces({ chatId, rows, itemOf, working })
  return { display, rows, parts, groups, places, itemOf, items }
}
