import { useEffect, useLayoutEffect } from 'react'
import { markEnd } from '@/lib/perf/instrumentation'
import { isCoarsePointer } from '@/lib/interaction/coarse-pointer'
import { useOlderTurns } from '@/features/agent/hooks/use-older-turns'
import type { useTranscriptFeed } from '@/features/agent/transcript/hooks/use-transcript-feed'
import { useTranscriptVirtualizer } from '@/features/agent/transcript/hooks/use-transcript-virtualizer'
import { ROW_GAP } from '@/features/agent/transcript/lib/layout/row-reach'
import type { RowVirtualizer } from '@/features/agent/transcript/lib/layout/row-virtualizer'
import { pinFloor } from '@/features/agent/transcript/lib/layout/scroll-observers'

const TOUCH_DOCK_ROOM_PX = 14
const WIDE_DOCK_ROOM_PX = 32

const dockRoom = () => (isCoarsePointer() ? TOUCH_DOCK_ROOM_PX : WIDE_DOCK_ROOM_PX)

interface LayoutQuery {
  chatId: string
  feed: ReturnType<typeof useTranscriptFeed>
  dockHeight?: number
  headerClearancePx?: number
}

interface RowMark {
  empty: boolean
}

interface FloorQuery {
  virtualizer: RowVirtualizer
  pinIndex: number
  released: boolean
  dockHeight: number
  headerClearancePx: number
}

function floorOf({ virtualizer, pinIndex, released, dockHeight, headerClearancePx }: FloorQuery) {
  const start = pinIndex < 0 ? undefined : virtualizer.measurementsCache[pinIndex]?.start
  if (start === undefined) return 0
  if (released) return virtualizer.getTotalSize() + ROW_GAP + dockHeight + dockRoom()
  return pinFloor(start, virtualizer.scrollRect?.height ?? 0, headerClearancePx)
}

function useFirstRowMark({ empty }: RowMark): void {
  useEffect(() => {
    if (empty) return
    const frame = requestAnimationFrame(() => markEnd('chat:first-row'))
    return () => cancelAnimationFrame(frame)
  }, [empty])
}

export function useTranscriptLayout({ chatId, feed, ...dock }: LayoutQuery) {
  const { model, pin, scroll, released } = feed
  const virtualizer = useTranscriptVirtualizer({ rows: model.rows, itemOf: model.itemOf, scroll })
  const measuring = virtualizer
    .getVirtualItems()
    .some((row) => !virtualizer.itemSizeCache.has(row.key))
  useOlderTurns(chatId, scroll.anchor.scrollRef, scroll.anchor.keepPlace)
  const { afterMeasuredCommit, afterSettledCommit } = scroll.anchor
  useLayoutEffect(() => (measuring ? afterMeasuredCommit() : afterSettledCommit()))
  const pinIndex = pin.pinnedId ? model.rows.indexOf(pin.pinnedId) : -1
  const floor = floorOf({
    virtualizer,
    pinIndex,
    released,
    dockHeight: dock.dockHeight ?? 0,
    headerClearancePx: dock.headerClearancePx ?? 0,
  })
  const empty = model.rows.length === 0
  useFirstRowMark({ empty })
  return { virtualizer, floor, empty }
}
