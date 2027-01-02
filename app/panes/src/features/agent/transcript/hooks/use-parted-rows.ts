import { useMemo, useState } from 'react'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { MessagePart } from '@/features/agent/transcript/lib/message/message-part'
import { messageParts } from '@/features/agent/transcript/lib/message/message-parts'

interface PartedRows {
  rows: string[]
  parts: Map<string, MessagePart>
}

const WHOLE: MessagePart[] = []
const NO_PARTS = new Map<string, MessagePart>()

const sameRows = (a: string[], b: string[]) =>
  a.length === b.length && a.every((id, at) => id === b[at])

function partsMemo() {
  const known = new WeakMap<TextItem, MessagePart[]>()
  return (item: TranscriptItem | undefined) => {
    if (item?.kind !== 'text') return WHOLE
    const parts = known.get(item) ?? messageParts(item)
    known.set(item, parts)
    return parts
  }
}

function partedRowsMemo() {
  const partsOf = partsMemo()
  let held: string[] = []
  return (order: string[], items: ItemMap | undefined): PartedRows => {
    const partsById = order.map((id) => partsOf(items?.get(id)))
    if (partsById.every((parts) => parts.length === 0)) return { rows: order, parts: NO_PARTS }
    const rows = partsById.flatMap((parts, at) =>
      parts.length ? parts.map((part) => part.id) : [order[at] ?? ''],
    )
    held = sameRows(held, rows) ? held : rows
    return { rows: held, parts: new Map(partsById.flat().map((part) => [part.id, part])) }
  }
}

export function usePartedRows(order: string[], items: ItemMap | undefined): PartedRows {
  const [partedRows] = useState(partedRowsMemo)
  return useMemo(() => partedRows(order, items), [partedRows, order, items])
}
