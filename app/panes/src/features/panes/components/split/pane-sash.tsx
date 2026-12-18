import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type PointerEvent as ReactPointerEvent,
  type RefObject,
} from 'react'
import { cn } from '@/lib/styling/class-names'
import { MIN_PANE_SIZE } from '../../constants/pane'
import { percentsToPx, pxToPercents } from '../../lib/layout/split-sizing'
import type { SplitDirection } from '../../types/drop/split-direction'

const HORIZONTAL = 'horizontal'
const VERTICAL = 'vertical'
const RESIZING_ATTRIBUTE = 'data-pane-resizing'
const POINTER_MOVE = 'pointermove'
const POINTER_UP = 'pointerup'
const POINTER_CANCEL = 'pointercancel'
const RESIZE_END = 'pane-resize-end'

interface PaneSashProps {
  direction: SplitDirection
  sizes: [number, number]
  containerRef: RefObject<HTMLDivElement | null>
  firstPaneRef: RefObject<HTMLDivElement | null>
  secondPaneRef: RefObject<HTMLDivElement | null>
  onResizeCommit: (sizes: [number, number]) => void
  minPx?: number
  className?: string
}

interface SashConfig {
  isHorizontal: boolean
  minPx: number
  sizes: [number, number]
  onResizeCommit: (sizes: [number, number]) => void
  sashRef: RefObject<HTMLDivElement | null>
  containerRef: RefObject<HTMLDivElement | null>
  firstPaneRef: RefObject<HTMLDivElement | null>
  secondPaneRef: RefObject<HTMLDivElement | null>
}

class SashDrag {
  private config: SashConfig
  private dragging = false
  private moved = false
  private liveFirstPx = 0
  private containerPx = 0
  private renderedBasis: [string, string] = ['', '']

  constructor(config: SashConfig) {
    this.config = config
  }

  configure(config: SashConfig): void {
    this.config = config
  }

  start(e: ReactPointerEvent<HTMLDivElement>): void {
    if (e.button !== 0) return
    e.preventDefault()
    const { containerRef, firstPaneRef, secondPaneRef, sizes } = this.config
    if (!containerRef.current) return
    this.containerPx = this.measureContainerPx()
    const [firstPx] = percentsToPx(this.containerPx, sizes)
    this.liveFirstPx = firstPx
    this.moved = false
    this.renderedBasis = [
      firstPaneRef.current?.style.flexBasis ?? '',
      secondPaneRef.current?.style.flexBasis ?? '',
    ]
    this.dragging = true
    window.addEventListener(POINTER_MOVE, this.handleMove)
    window.addEventListener(POINTER_UP, this.handleUp)
    window.addEventListener(POINTER_CANCEL, this.handleUp)
  }

  teardown(): void {
    if (!this.dragging) return
    this.dragging = false
    window.removeEventListener(POINTER_MOVE, this.handleMove)
    window.removeEventListener(POINTER_UP, this.handleUp)
    window.removeEventListener(POINTER_CANCEL, this.handleUp)
    if (this.moved) this.restoreRenderedBasis()
    this.moved = false
  }

  private measureContainerPx(): number {
    const { containerRef, sashRef, isHorizontal } = this.config
    const container = containerRef.current
    if (!container) return 0
    const rect = container.getBoundingClientRect()
    const total = isHorizontal ? rect.width : rect.height
    const sash = sashRef.current
    const sashPx = sash ? (isHorizontal ? sash.offsetWidth : sash.offsetHeight) : 0
    return Math.max(0, total - sashPx)
  }

  private restoreRenderedBasis(): void {
    const { firstPaneRef, secondPaneRef } = this.config
    const [firstBasis, secondBasis] = this.renderedBasis
    document.documentElement.removeAttribute(RESIZING_ATTRIBUTE)
    window.dispatchEvent(new CustomEvent(RESIZE_END))
    if (firstPaneRef.current) firstPaneRef.current.style.flexBasis = firstBasis
    if (secondPaneRef.current) secondPaneRef.current.style.flexBasis = secondBasis
  }

  private beginMove(): void {
    this.moved = true
    document.documentElement.setAttribute(RESIZING_ATTRIBUTE, '1')
  }

  private readonly handleMove = (ev: globalThis.PointerEvent): void => {
    const { containerRef, firstPaneRef, secondPaneRef, isHorizontal, minPx } = this.config
    const container = containerRef.current
    if (!container) return
    if (!this.moved) this.beginMove()
    const rect = container.getBoundingClientRect()
    this.containerPx = this.measureContainerPx()
    const pointerPx = isHorizontal ? ev.clientX - rect.left : ev.clientY - rect.top
    const [firstPct, secondPct] = pxToPercents(this.containerPx, pointerPx, minPx)
    const [firstPx, secondPx] = percentsToPx(this.containerPx, [firstPct, secondPct])
    this.liveFirstPx = firstPx
    if (firstPaneRef.current) firstPaneRef.current.style.flexBasis = `${firstPx}px`
    if (secondPaneRef.current) secondPaneRef.current.style.flexBasis = `${secondPx}px`
  }

  private readonly handleUp = (ev: globalThis.PointerEvent): void => {
    if (!this.moved) {
      this.teardown()
      ev.preventDefault()
      return
    }
    const { minPx, sizes, onResizeCommit } = this.config
    const resized = pxToPercents(this.containerPx, this.liveFirstPx, minPx)
    const finalSizes = this.containerPx > 0 ? resized : sizes
    this.teardown()
    onResizeCommit(finalSizes)
    ev.preventDefault()
  }
}

export function PaneSash({
  direction,
  sizes,
  containerRef,
  firstPaneRef,
  secondPaneRef,
  onResizeCommit,
  minPx = MIN_PANE_SIZE,
  className,
}: PaneSashProps) {
  const isHorizontal = direction === HORIZONTAL
  const sashRef = useRef<HTMLDivElement>(null)
  const config: SashConfig = {
    isHorizontal,
    minPx,
    sizes,
    onResizeCommit,
    sashRef,
    containerRef,
    firstPaneRef,
    secondPaneRef,
  }
  const [drag] = useState(() => new SashDrag(config))
  useEffect(() => drag.configure(config))
  useEffect(() => () => drag.teardown(), [drag])
  const handlePointerDown = useCallback(
    (e: ReactPointerEvent<HTMLDivElement>) => drag.start(e),
    [drag],
  )

  return (
    <div
      ref={sashRef}
      role="separator"
      aria-orientation={isHorizontal ? VERTICAL : HORIZONTAL}
      data-slot="resizable-handle"
      onPointerDown={handlePointerDown}
      className={cn(
        'relative z-10 flex shrink-0 items-center justify-center ring-offset-background',
        'transition-colors hover:bg-border/60',
        isHorizontal ? 'w-1.5 cursor-col-resize' : 'h-1.5 w-full cursor-row-resize',
        className,
      )}
    />
  )
}
