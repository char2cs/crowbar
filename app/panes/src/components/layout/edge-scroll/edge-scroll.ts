import type { EdgeScroller } from './edge-scroller'
import type { EdgeScrollHandlers } from './edge-scroll-handlers'

const EDGE_SCROLL_BAND_PX = 36

const EDGE_SCROLL_MAX_STEP_PX = 14

function ramp(distance: number): number {
  const t = Math.min(1, Math.max(0, 1 - distance / EDGE_SCROLL_BAND_PX))
  return Math.max(1, Math.round(t * EDGE_SCROLL_MAX_STEP_PX))
}

function edgeScrollStep(pointer: number, top: number, height: number): number {
  if (height <= 0) return 0
  const fromTop = pointer - top
  const fromBottom = top + height - pointer
  if (fromTop < EDGE_SCROLL_BAND_PX) return -ramp(fromTop)
  if (fromBottom < EDGE_SCROLL_BAND_PX) return ramp(fromBottom)
  return 0
}

type ScrollBox = { top: number; height: number } | { left: number; width: number }

type ScrollProperty = 'scrollLeft' | 'scrollTop'

interface ScrollAxis {
  start: number
  size: number
  read: () => number
  write: (value: number) => void
}

function setScroll(el: HTMLElement, property: ScrollProperty, value: number) {
  el[property] = value
}

function axisOf(
  el: HTMLElement,
  property: ScrollProperty,
  start: number,
  size: number,
): ScrollAxis {
  return {
    start,
    size,
    read: () => el[property],
    write: (value) => setScroll(el, property, value),
  }
}

function scrollAxis(el: HTMLElement, box: ScrollBox): ScrollAxis {
  if ('left' in box) return axisOf(el, 'scrollLeft', box.left, box.width)
  return axisOf(el, 'scrollTop', box.top, box.height)
}

export function createEdgeScroller(
  el: HTMLElement,
  box: ScrollBox,
  handlers: EdgeScrollHandlers,
): EdgeScroller {
  const axis = scrollAxis(el, box)
  let frame: number | null = null
  let step = 0

  const halt = () => {
    if (frame === null) return
    cancelAnimationFrame(frame)
    frame = null
    handlers.onRunningChange?.(false)
  }

  const advance = () => {
    const before = axis.read()
    axis.write(before + step)
    if (axis.read() !== before) handlers.onScrolled()
    frame = requestAnimationFrame(tick)
  }

  const tick = () => (step === 0 ? halt() : advance())

  const update = (pointer: number) => {
    step = edgeScrollStep(pointer, axis.start, axis.size)
    if (step === 0 || frame !== null) return
    handlers.onRunningChange?.(true)
    frame = requestAnimationFrame(tick)
  }

  const stop = () => {
    step = 0
    halt()
  }

  return { update, stop }
}
