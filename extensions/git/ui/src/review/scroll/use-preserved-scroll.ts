import { useLayoutEffect, useRef, type MutableRefObject, type RefObject } from 'react'
import type { ScrollMemory } from './scroll-memory'

const SCROLL_EVENT = 'scroll'

const PASSIVE = { passive: true } as const

interface Pending {
  target: number | null
}

function trackScroll(
  container: HTMLElement,
  key: string,
  memory: ScrollMemory,
  settled: () => boolean,
): () => void {
  const onScroll = () => {
    if (settled()) memory.remember(key, container.scrollTop)
  }
  container.addEventListener(SCROLL_EVENT, onScroll, PASSIVE)
  return () => {
    container.removeEventListener(SCROLL_EVENT, onScroll)
    if (settled() && container.isConnected) memory.remember(key, container.scrollTop)
  }
}

function restoreTo(container: HTMLElement, target: number): number | null {
  container.scrollTop = target
  return container.scrollTop < target ? target : null
}

function chaseTarget(container: HTMLElement, pending: Pending): (() => void) | undefined {
  const target = pending.target
  if (target === null || typeof ResizeObserver === 'undefined') return
  let applied = container.scrollTop
  const detach = () => {
    observer.disconnect()
    container.removeEventListener(SCROLL_EVENT, onScroll)
  }
  const settle = () => {
    pending.target = null
    detach()
  }
  const onScroll = () => {
    if (container.scrollTop !== applied) settle()
  }
  const observer = new ResizeObserver(() => {
    container.scrollTop = target
    applied = container.scrollTop
    if (applied >= target) settle()
  })
  container.addEventListener(SCROLL_EVENT, onScroll, PASSIVE)
  observer.observe(container)
  Array.from(container.children).forEach((child) => observer.observe(child))
  return detach
}

function restoreOnce(
  container: HTMLElement,
  key: string,
  restoredKey: MutableRefObject<string | null>,
  state: { pending: Pending; memory: ScrollMemory },
): void {
  if (restoredKey.current === key) return
  restoredKey.current = key
  state.pending.target = restoreTo(container, state.memory.recall(key))
}

export function usePreservedScroll(
  containerRef: RefObject<HTMLElement | null>,
  key: string | null,
  contentSize: number,
  memory: ScrollMemory,
): void {
  const restoredKey = useRef<string | null>(null)
  const pending = useRef<Pending>({ target: null })

  useLayoutEffect(() => {
    const container = containerRef.current
    if (!container || !key) return
    const settled = () => restoredKey.current === key && pending.current.target === null
    return trackScroll(container, key, memory, settled)
  }, [containerRef, key, memory])

  useLayoutEffect(() => {
    const container = containerRef.current
    if (!container || !key) return
    if (contentSize === 0) return
    restoreOnce(container, key, restoredKey, { pending: pending.current, memory })
    return chaseTarget(container, pending.current)
  }, [containerRef, key, contentSize, memory])
}
