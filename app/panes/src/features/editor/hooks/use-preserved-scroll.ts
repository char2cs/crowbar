import { useLayoutEffect, useRef, type RefObject } from 'react'
import { EDITOR_CONSTANTS } from '@/features/editor/config/constants'

const MAX_ENTRIES = EDITOR_CONSTANTS.MAX_POSITION_CACHE_SIZE

const SCROLL_EVENT = 'scroll'

const scrollOffsets = new Map<string, number>()

interface ScrollState {
  restoredKey: string | null
  pendingTarget: number | null
}

function rememberScroll(key: string, scrollTop: number): void {
  scrollOffsets.delete(key)
  scrollOffsets.set(key, scrollTop)
  if (scrollOffsets.size <= MAX_ENTRIES) return
  const oldest = scrollOffsets.keys().next().value
  if (oldest !== undefined) scrollOffsets.delete(oldest)
}

function getPreservedScroll(key: string): number {
  return scrollOffsets.get(key) ?? 0
}

function trackScroll(container: HTMLElement, key: string, state: ScrollState): () => void {
  const onScroll = () => {
    if (state.pendingTarget === null) rememberScroll(key, container.scrollTop)
  }
  container.addEventListener(SCROLL_EVENT, onScroll, { passive: true })

  return () => {
    container.removeEventListener(SCROLL_EVENT, onScroll)
    const settled = state.restoredKey === key && state.pendingTarget === null
    if (settled && container.isConnected) rememberScroll(key, container.scrollTop)
  }
}

function restoreOnKeyChange(container: HTMLElement, key: string, state: ScrollState): void {
  if (state.restoredKey === key) return
  state.restoredKey = key
  state.pendingTarget = null

  const target = getPreservedScroll(key)
  container.scrollTop = target
  if (container.scrollTop < target) state.pendingTarget = target
}

class ScrollHold {
  private applied: number
  private readonly observer = new ResizeObserver(() => this.reapply())

  constructor(
    private readonly container: HTMLElement,
    private readonly target: number,
    private readonly state: ScrollState,
  ) {
    this.applied = container.scrollTop
  }

  start(): () => void {
    this.container.addEventListener(SCROLL_EVENT, this.onScroll, { passive: true })
    this.observer.observe(this.container)
    for (const child of Array.from(this.container.children)) this.observer.observe(child)
    return this.detach
  }

  private readonly detach = (): void => {
    this.observer.disconnect()
    this.container.removeEventListener(SCROLL_EVENT, this.onScroll)
  }

  private readonly onScroll = (): void => {
    if (this.container.scrollTop !== this.applied) this.settle()
  }

  private reapply(): void {
    this.container.scrollTop = this.target
    this.applied = this.container.scrollTop
    if (this.applied >= this.target) this.settle()
  }

  private settle(): void {
    this.state.pendingTarget = null
    this.detach()
  }
}

export function usePreservedScroll(
  containerRef: RefObject<HTMLElement | null>,
  { key, isContentReady }: { key: string | null; isContentReady: boolean },
): void {
  const stateRef = useRef<ScrollState>({ restoredKey: null, pendingTarget: null })

  useLayoutEffect(() => {
    const container = containerRef.current
    if (!container || !key) return
    return trackScroll(container, key, stateRef.current)
  }, [containerRef, key])

  useLayoutEffect(() => {
    const container = containerRef.current
    if (!container || !key) return
    if (!isContentReady) return

    const state = stateRef.current
    restoreOnKeyChange(container, key, state)

    const target = state.pendingTarget
    if (target === null || typeof ResizeObserver === 'undefined') return

    return new ScrollHold(container, target, state).start()
  }, [containerRef, key, isContentReady])
}
