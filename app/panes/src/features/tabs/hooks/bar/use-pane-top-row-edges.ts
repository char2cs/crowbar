import { useLayoutEffect, useRef, useState } from 'react'
import type { Dispatch, RefObject, SetStateAction } from 'react'
import { useHasViewStrip } from '@/features/panes/hooks/view/use-tab-view-ids'

const EDGE_THRESHOLD = 20

interface Edges {
  left: boolean
  right: boolean
  top: boolean
}

interface UsePaneTopRowEdgesResult {
  rowRef: RefObject<HTMLDivElement | null>
  isAtLeftEdge: boolean
  isAtRightEdge: boolean
  isAtTopEdge: boolean
}

const NO_EDGES: Edges = { left: false, right: false, top: false }

function readEdges(el: HTMLElement, measured: RefObject<boolean>): Edges | null {
  const rect = el.getBoundingClientRect()
  const hasBox = rect.width > 0 || rect.height > 0
  if (!hasBox && measured.current) return null
  if (hasBox) measured.current = true
  return {
    left: rect.left < EDGE_THRESHOLD,
    right: rect.right > window.innerWidth - EDGE_THRESHOLD,
    top: rect.top < EDGE_THRESHOLD,
  }
}

function sameEdges(a: Edges, b: Edges) {
  return a.left === b.left && a.right === b.right && a.top === b.top
}

function watchRowEdges(
  el: HTMLElement,
  measured: RefObject<boolean>,
  setEdges: Dispatch<SetStateAction<Edges>>,
) {
  function check() {
    const edges = readEdges(el, measured)
    if (edges) setEdges((previous) => (sameEdges(previous, edges) ? previous : edges))
  }
  check()
  const observer = new ResizeObserver(check)
  observer.observe(el)
  window.addEventListener('resize', check)
  return () => {
    observer.disconnect()
    window.removeEventListener('resize', check)
  }
}

export function usePaneTopRowEdges(sidebarPosition?: string): UsePaneTopRowEdgesResult {
  const hasViewStrip = useHasViewStrip()
  const rowRef = useRef<HTMLDivElement>(null)
  const measuredRef = useRef(false)
  const [edges, setEdges] = useState(NO_EDGES)

  useLayoutEffect(
    () => (rowRef.current ? watchRowEdges(rowRef.current, measuredRef, setEdges) : undefined),
    [sidebarPosition, hasViewStrip],
  )

  return { rowRef, isAtLeftEdge: edges.left, isAtRightEdge: edges.right, isAtTopEdge: edges.top }
}
