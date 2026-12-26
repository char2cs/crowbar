import { AnimatePresence, domAnimation, LazyMotion, m } from 'framer-motion'
import type { CSSProperties, ReactNode, RefObject, WheelEvent as ReactWheelEvent } from 'react'
import { createPortal } from 'react-dom'
import { dropdownRootVariants } from '@/components/ui/context-menu/dropdown-styles'
import type { AnchorAlign } from '@/components/ui/anchored-toast/anchor-align'
import type { AnchorSide } from '@/components/ui/anchored-toast/anchor-side'
import { cn } from '@/lib/styling/class-names'

const SCROLLABLE_OVERFLOWS = ['auto', 'scroll']
const SLIDE_OFFSET_PX = 4
const TOP = 'top'

function consumesWheel(node: HTMLElement, deltaY: number) {
  const { overflowY } = window.getComputedStyle(node)
  const maxScrollTop = node.scrollHeight - node.clientHeight
  const isScrollable = SCROLLABLE_OVERFLOWS.includes(overflowY) && maxScrollTop > 0
  const canScrollUp = deltaY < 0 && node.scrollTop > 0
  const canScrollDown = deltaY > 0 && node.scrollTop < maxScrollTop

  return isScrollable && (canScrollUp || canScrollDown)
}

function chainFrom(node: HTMLElement | null, root: HTMLElement): HTMLElement[] {
  if (!node) return []
  if (node === root) return [node]

  return [node, ...chainFrom(node.parentElement, root)]
}

function containScrollChain(event: ReactWheelEvent<HTMLDivElement>) {
  const { deltaY } = event
  const start = event.target instanceof HTMLElement ? event.target : null

  if (deltaY === 0) return
  if (chainFrom(start, event.currentTarget).some((node) => consumesWheel(node, deltaY))) return

  event.preventDefault()
  event.stopPropagation()
}

function slideOffset(side: AnchorSide) {
  return side === TOP ? SLIDE_OFFSET_PX : -SLIDE_OFFSET_PX
}

const TRANSFORM_ORIGIN: Record<`${AnchorSide}-${AnchorAlign}`, string> = {
  'bottom-start': 'top left',
  'bottom-end': 'top right',
  'top-start': 'bottom left',
  'top-end': 'bottom right',
}

export function MenuPopover({
  isOpen,
  menuRef,
  children,
  className,
  portalContainer,
  style,
  animated,
  side,
  align,
}: {
  isOpen: boolean
  menuRef: RefObject<HTMLDivElement | null>
  children: ReactNode
  className?: string
  portalContainer?: Element | DocumentFragment | null
  style?: CSSProperties
  animated: boolean
  side: AnchorSide
  align: AnchorAlign
}) {
  if (typeof document === 'undefined') return null

  const node = isOpen ? (
    <m.div
      ref={menuRef}
      data-prevent-dialog-escape="true"
      onMouseDown={(event) => event.stopPropagation()}
      onPointerDown={(event) => event.stopPropagation()}
      onWheelCapture={containScrollChain}
      initial={animated ? { opacity: 0, y: slideOffset(side) } : false}
      animate={{ opacity: 1, y: 0 }}
      exit={animated ? { opacity: 0, y: slideOffset(side) } : { opacity: 1 }}
      transition={animated ? { duration: 0.12, ease: 'easeOut' } : { duration: 0 }}
      className={cn(dropdownRootVariants(), className)}
      style={{ transformOrigin: TRANSFORM_ORIGIN[`${side}-${align}`], ...style }}
    >
      {children}
    </m.div>
  ) : null

  return createPortal(
    <LazyMotion features={domAnimation}>
      <AnimatePresence>{node}</AnimatePresence>
    </LazyMotion>,
    portalContainer ?? document.body,
  )
}
