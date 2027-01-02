import { useCallback, useDeferredValue, useLayoutEffect, useState } from 'react'
import { elementScroll, useVirtualizer } from '@tanstack/react-virtual'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { useTranscriptScroll } from '@/features/agent/transcript/hooks/pin/use-transcript-scroll'
import type { RowVirtualizer } from '@/features/agent/transcript/lib/layout/row-virtualizer'
import { reachRange, rowHeightsMemo } from '@/features/agent/transcript/lib/layout/row-reach'
import { keepsRowsStill, measureRow } from '@/features/agent/transcript/lib/layout/scroll-observers'

const OVERSCAN = 12
const FIRST_OVERSCAN = 1

const scrollThen =
  (afterWrite: () => void): typeof elementScroll =>
  (offset, options, instance) => {
    const isCorrection = options.adjustments !== undefined
    if (isCorrection && instance.scrollElement?.scrollTop === 0) return
    elementScroll(offset, options, instance)
    afterWrite()
  }

interface VirtualizerQuery {
  rows: string[]
  itemOf: (id: string) => TranscriptItem | undefined
  scroll: ReturnType<typeof useTranscriptScroll>
}

export function useTranscriptVirtualizer({ rows, itemOf, scroll }: VirtualizerQuery) {
  const { anchor, observeElementRect, observeOffset } = scroll
  const [heightOf] = useState(rowHeightsMemo)
  const getItemKey = useCallback((index: number) => rows[index] ?? index, [rows])
  const sizeOf = (index: number): number => {
    const id = rows[index] ?? ''
    const known = virtualizer.itemSizeCache.get(id)
    return known ?? heightOf(id, itemOf(id), virtualizer.scrollRect?.width)
  }
  const overscan = useDeferredValue(OVERSCAN, FIRST_OVERSCAN)
  const virtualizer: RowVirtualizer = useVirtualizer<HTMLDivElement, HTMLDivElement>({
    count: rows.length,
    getScrollElement: () => anchor.scrollRef.current,
    estimateSize: sizeOf,
    overscan,
    rangeExtractor: reachRange(sizeOf, overscan),
    measureElement: measureRow,
    getItemKey,
    observeElementRect,
    observeElementOffset: observeOffset,
    scrollToFn: scrollThen(anchor.noteScrollWrite),
    useFlushSync: false,
  })
  const { holdsBottom } = anchor
  useLayoutEffect(() => {
    virtualizer.shouldAdjustScrollPositionOnItemSizeChange = keepsRowsStill(holdsBottom)
  }, [virtualizer, holdsBottom])
  return virtualizer
}
