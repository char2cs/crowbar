import { flushSync } from 'react-dom'
import { observeElementOffset, type VirtualItem } from '@tanstack/react-virtual'
<<<<<<< HEAD:app/panes/src/features/agent/transcript/lib/scroll-observers.ts
import { layoutHeight } from '@/lib/styling/layout-size'
import type { RowVirtualizer } from '@/features/agent/transcript/lib/row/row-virtualizer'
=======
import { layoutHeight } from '@/lib/styling/layout-size'
import type { RowVirtualizer } from '@/features/agent/transcript/lib/row/row-virtualizer'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/transcript/lib/row/scroll-observers.ts

interface Size {
  width: number
  height: number
}

type OffsetReport = (offset: number) => void

export function measureRow(
  el: HTMLDivElement,
  _entry: ResizeObserverEntry | undefined,
  instance: RowVirtualizer,
): number {
  const height = Math.round(layoutHeight(el))
  if (height > 0) return height
  const key = instance.options.getItemKey(instance.indexFromElement(el))
  return instance.itemSizeCache.get(key) ?? height
}

const sizeOf = (entry: ResizeObserverEntry | undefined, element: HTMLElement): Size => {
  const box = entry?.borderBoxSize?.[0]
  if (!box) return element.getBoundingClientRect()
  return { width: box.inlineSize, height: box.blockSize }
}

const paneResizing = () => document.documentElement.hasAttribute('data-pane-resizing')

class SizeWatch {
  private held: Size | null = null

  constructor(
    private readonly element: HTMLElement,
    private readonly report: (size: Size) => void,
  ) {}

  start(): () => void {
    const observer = new ResizeObserver(([entry]) => this.resized(entry))
    observer.observe(this.element, { box: 'border-box' })
    this.report(this.element.getBoundingClientRect())
    window.addEventListener('pane-resize-end', this.release)
    return () => this.stop(observer)
  }

  private stop(observer: ResizeObserver): void {
    observer.disconnect()
    window.removeEventListener('pane-resize-end', this.release)
  }

  private resized(entry: ResizeObserverEntry | undefined): void {
    const size = sizeOf(entry, this.element)
    this.held = paneResizing() ? { width: size.width, height: size.height } : null
    if (!this.held) flushSync(() => this.report(size))
  }

  private readonly release = (): void => {
    const held = this.held
    this.held = null
    if (held) this.report(held)
  }
}

const rounded = ({ width, height }: Size): Size => ({
  width: Math.round(width),
  height: Math.round(height),
})

const sizeReporter = (cb: (rect: Size) => void, onReport: () => void) => (size: Size) => {
  if (size.width > 0 || size.height > 0) cb(rounded(size))
  onReport()
}

export const observeScrollRectFor =
  (onReport: () => void) => (instance: RowVirtualizer, cb: (rect: Size) => void) => {
    const element = instance.scrollElement
    if (!element) return
    return new SizeWatch(element, sizeReporter(cb, onReport)).start()
  }

export const keepsRowsStill =
  (holdsBottom: () => boolean) => (item: VirtualItem, _delta: number, instance: RowVirtualizer) => {
    if (holdsBottom()) return false
    const offset = (instance.scrollOffset ?? 0) + instance.scrollAdjustments
    if (!instance.itemSizeCache.has(item.key)) return item.start < offset
    return item.end <= offset && instance.scrollDirection !== 'backward'
  }

export const observeScrollOffsetFor =
  (hear: (report: OffsetReport | null) => void) =>
  (instance: RowVirtualizer, cb: (offset: number, isScrolling: boolean) => void) => {
    if (!instance.scrollElement) return
    hear((offset) => cb(offset, false))
    const stop = observeElementOffset(instance, cb)
    return () => {
      hear(null)
      stop?.()
    }
  }

export const pinFloor = (start: number, viewport: number, header: number) =>
  Math.max(0, start + viewport - header)
