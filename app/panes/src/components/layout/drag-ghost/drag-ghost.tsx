import { forwardRef, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { cn } from '@/lib/styling/class-names'
import { STACK_STEP_PX } from './drag-ghost-rows'
import {
  ROW_HAS_VIEW_IDLE,
  ROW_INACTIVE,
  ROW_NEST_TARGET,
  TAB_IDLE,
} from '@/components/sidebar/workspace-row-base'
import type { GrabOffset } from './grab-offset'
import type { GhostRows } from './ghost-rows'

export function grabOffsetFrom(rect: DOMRect, pointerX: number, pointerY: number): GrabOffset {
  return {
    dx: Math.min(Math.max(pointerX - rect.left, 0), rect.width),
    dy: Math.min(Math.max(pointerY - rect.top, 0), rect.height),
  }
}

const DRAG_GHOST_MAX_ROWS = 3

const STACK_BACK_OPACITY = '0.25'

interface DragGhostProps {
  origin: { x: number; y: number } | null
  children: ReactNode
  className?: string
}

export function ghostTransform(x: number, y: number): string {
  return `translate3d(${x}px, ${y}px, 0)`
}

function ghostStyle(origin: DragGhostProps['origin']) {
  return { transform: ghostTransform(origin?.x ?? 0, origin?.y ?? 0) }
}

export const DragGhost = forwardRef<HTMLDivElement, DragGhostProps>(function DragGhost(
  { origin, children, className },
  ref,
) {
  return createPortal(
    <div
      ref={ref}
      data-drag-ghost=""
      className={cn('pointer-events-none fixed top-0 left-0 z-50', className)}
      style={ghostStyle(origin)}
    >
      {children}
    </div>,
    document.body,
  )
})

export const LIFTED =
  'control-surface outline outline-1 outline-border! shadow-md shadow-black/15 ' +
  'inset-shadow-[0_1px_var(--elevated-highlight)]'

const AMBIENT = `${ROW_INACTIVE} ${ROW_HAS_VIEW_IDLE} ${ROW_NEST_TARGET} ${TAB_IDLE}`.split(/\s+/)

const INVERSE_MARKER = 'foreground-inverse'

function stripInverseClasses(el: HTMLElement): void {
  for (const cls of [...el.classList]) if (cls.includes(INVERSE_MARKER)) el.classList.remove(cls)
}

function liftClone(clone: HTMLElement): void {
  for (const cls of AMBIENT) clone.classList.remove(cls)
  const inverse = clone.querySelectorAll<HTMLElement>(`[class*="${INVERSE_MARKER}"]`)
  for (const el of [clone, ...inverse]) stripInverseClasses(el)
  for (const cls of LIFTED.split(/\s+/)) clone.classList.add(cls)
}

export function cloneGhostRows(elements: readonly HTMLElement[], count: number): GhostRows {
  const shown = elements.slice(0, DRAG_GHOST_MAX_ROWS)
  const rects = shown.map((el) => el.getBoundingClientRect())

  const nodes = shown.map((el, i) => {
    const clone = el.cloneNode(true) as HTMLElement
    clone.removeAttribute('id')
    liftClone(clone)
    clone.style.position = 'absolute'
    clone.style.left = '0'
    clone.style.top = '0'
    clone.style.margin = '0'
    clone.style.width = `${rects[i].width}px`
    clone.style.transform = `translate(${i * STACK_STEP_PX}px, ${i * STACK_STEP_PX}px)`
    clone.style.opacity = i === 0 ? '1' : STACK_BACK_OPACITY
    clone.style.zIndex = String(DRAG_GHOST_MAX_ROWS - i)
    return clone
  })

  return { nodes, width: rects[0]?.width ?? 0, height: rects[0]?.height ?? 0, count }
}

export function cloneGhostTab(shell: HTMLElement): GhostRows {
  const rect = shell.getBoundingClientRect()
  const clone = shell.cloneNode(true) as HTMLElement
  clone.removeAttribute('id')
  for (const el of [clone, ...clone.querySelectorAll<HTMLElement>('[data-testid]')]) {
    el.removeAttribute('data-testid')
  }
  liftClone(clone)
  clone.style.position = 'absolute'
  clone.style.left = '0'
  clone.style.top = '0'
  clone.style.margin = '0'
  clone.style.width = `${rect.width}px`
  return { nodes: [clone], width: rect.width, height: rect.height, count: 1 }
}
