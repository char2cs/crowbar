import { useCallback, useRef } from 'react'
import type { ScrollMemory } from '@/review/scroll/scroll-memory'
import { usePreservedScroll } from '@/review/scroll/use-preserved-scroll'

export function useSurfaceScroller(key: string, itemCount: number, memory: ScrollMemory) {
  const scrollerRef = useRef<HTMLDivElement | null>(null)
  const markScroller = useCallback((node: HTMLDivElement | null) => {
    scrollerRef.current = node
    if (node != null) node.dataset.reviewCodeViewScroller = ''
  }, [])
  usePreservedScroll(scrollerRef, key, itemCount, memory)
  return markScroller
}
