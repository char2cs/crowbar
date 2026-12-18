import { useCallback, useRef } from 'react'
import type { RefObject } from 'react'
import { usePaneTopRowEdges } from './use-pane-top-row-edges'

interface UseTabBarScrollOptions {
  sidebarPosition: string
  draggedBufferId: string | null
}

interface UseTabBarScrollResult {
  tabBarRef: RefObject<HTMLDivElement | null>
  scrollRef: RefObject<HTMLDivElement | null>
  isAtLeftEdge: boolean
  isAtRightEdge: boolean
  isAtTopEdge: boolean
  handleWheel: (e: React.WheelEvent<HTMLDivElement>) => void
}

function wheelScrollTarget(e: React.WheelEvent<HTMLDivElement>, container: HTMLElement) {
  if (container.scrollWidth <= container.clientWidth + 1) return null
  const hasHorizontalIntent = Math.abs(e.deltaX) > 0
  const hasShiftedVerticalIntent = e.shiftKey && Math.abs(e.deltaY) > 0
  const hasVerticalFallback = Math.abs(e.deltaX) === 0 && Math.abs(e.deltaY) > 0
  const hasIntent = hasHorizontalIntent || hasShiftedVerticalIntent || hasVerticalFallback
  if (!hasIntent) return null
  const delta = hasHorizontalIntent ? e.deltaX : e.deltaY
  const maxScrollLeft = container.scrollWidth - container.clientWidth
  if (delta === 0 || maxScrollLeft <= 0) return null
  const next = Math.max(0, Math.min(container.scrollLeft + delta, maxScrollLeft))
  return next === container.scrollLeft ? null : next
}

export function useTabBarScroll({
  sidebarPosition,
  draggedBufferId,
}: UseTabBarScrollOptions): UseTabBarScrollResult {
  const {
    rowRef: tabBarRef,
    isAtLeftEdge,
    isAtRightEdge,
    isAtTopEdge,
  } = usePaneTopRowEdges(sidebarPosition)
  const scrollRef = useRef<HTMLDivElement>(null)

  const handleWheel = useCallback(
    (e: React.WheelEvent<HTMLDivElement>) => {
      const container = scrollRef.current
      if (!container) return
      if (draggedBufferId) return
      if (e.ctrlKey || e.metaKey) return
      const target = wheelScrollTarget(e, container)
      if (target === null) return
      e.preventDefault()
      container.scrollLeft = target
    },
    [draggedBufferId],
  )

  return { tabBarRef, scrollRef, isAtLeftEdge, isAtRightEdge, isAtTopEdge, handleWheel }
}
