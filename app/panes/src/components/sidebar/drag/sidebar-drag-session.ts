import type { PointerEvent } from 'react'
import {
  cloneGhostRows,
  ghostTransform,
  grabOffsetFrom,
} from '@/components/layout/drag-ghost/drag-ghost'
import type { GrabOffset } from '@/components/layout/drag-ghost/grab-offset'
import { createEdgeScroller } from '@/components/layout/edge-scroll/edge-scroll'
import type { EdgeScrollHandlers } from '@/components/layout/edge-scroll/edge-scroll-handlers'
import type { EdgeScroller } from '@/components/layout/edge-scroll/edge-scroller'
import { sameDrop } from '@/components/tree-dnd/policy/drop-core'
import type { DropMode } from '@/components/tree-dnd/policy/drop-mode'
import { clearDropHover } from '@/features/panes/stores/drag-store'
import type { UseSidebarDragOptions } from '@/components/sidebar/hooks/use-sidebar-drag-options'
import type { DragRow } from '@/components/sidebar/row/drag/drag-row'
import type { ResolvedPaneHit } from '@/components/sidebar/drop/resolved-pane-hit'
import type { RowDragExtra } from '@/components/sidebar/row/drag/row-drag-extra'
import {
  followDropLine,
  hitTest,
  paintDropLine,
  paintPaneHit,
  publishPaneZonePreview,
  rowDom,
  samePaneHit,
  settleDropLine,
} from '@/components/sidebar/drag/sidebar-drag-hover'
import { commitRowDrop, dispatchDrop } from '@/components/sidebar/drop/sidebar-drop-dispatch'
import type { SidebarDragView } from '@/components/sidebar/drag/sidebar-drag-view'
import { createStripDrag } from '@/components/sidebar/view-tab/tab-strip-drag'
import type { StripDrag } from '@/components/sidebar/view-tab/strip-drag'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'

const SIDEBAR_DRAG_THRESHOLD_PX = 8

const NO_IDS: ReadonlySet<string> = new Set<string>()

const DRAGGING_ATTRIBUTE = 'data-row-dragging'

const SELECT_START = 'selectstart'

const WHEEL = 'wheel'

type Hit = ReturnType<typeof hitTest>

interface ActiveDrag {
  subjects: readonly SidebarRow[]
  pointer: { x: number; y: number }
}

interface PendingDrag {
  row: SidebarRow
  startX: number
  startY: number
  target: HTMLElement
  pointerId: number
}

interface ScrollSpan {
  left: number
  right: number
}

const preventDefault = (e: Event) => e.preventDefault()

function suppressNextClick(): void {
  const swallow = (e: MouseEvent) => {
    e.stopPropagation()
    e.preventDefault()
  }
  window.addEventListener('click', swallow, { capture: true, once: true })
  setTimeout(() => window.removeEventListener('click', swallow, { capture: true }), 0)
}

function tryCapturePointer(target: Element, pointerId: number): boolean {
  if (!target.isConnected) return false
  try {
    target.setPointerCapture(pointerId)
    return true
  } catch {
    return false
  }
}

function withinSpan(span: ScrollSpan | null, x: number): boolean {
  return span !== null && x >= span.left && x <= span.right
}

export class SidebarDragSession {
  readonly ghostRef: { current: HTMLDivElement | null } = { current: null }
  ghostOrigin: { x: number; y: number } | null = null
  private readonly optionsRef: { current: UseSidebarDragOptions }
  private readonly view: SidebarDragView
  private dropLine: HTMLDivElement | null = null
  private lastHit: Hit = null
  private dropTarget: (DragRow & { mode: DropMode }) | null = null
  private paneHit: ResolvedPaneHit | null = null
  private edgeScroller: EdgeScroller | null = null
  private scrollSpan: ScrollSpan | null = null
  private wheelLockScroller: HTMLElement | null = null
  private strip: StripDrag | null = null
  private grab: GrabOffset = { dx: 0, dy: 0 }
  private active: ActiveDrag | null = null
  private pending: PendingDrag | null = null

  constructor(optionsRef: { current: UseSidebarDragOptions }, view: SidebarDragView) {
    this.optionsRef = optionsRef
    this.view = view
  }

  private get options(): UseSidebarDragOptions {
    return this.optionsRef.current
  }

  readonly dragProps = (
    row: SidebarRow,
    extra?: RowDragExtra,
  ): Record<string, string | undefined> => rowDom.props({ ...row, ...extra })

  readonly attachDropLine = (el: HTMLDivElement | null): void => {
    this.dropLine = el
    paintDropLine(el, this.lastHit)
  }

  readonly pointerDown = (row: SidebarRow, e: PointerEvent): void => {
    if (e.button !== 0) return
    if (this.active) return
    document.addEventListener(SELECT_START, preventDefault)
    this.pending = {
      row,
      startX: e.clientX,
      startY: e.clientY,
      target: e.currentTarget as HTMLElement,
      pointerId: e.pointerId,
    }
  }

  attach(): () => void {
    window.addEventListener('pointermove', this.onPointerMove)
    window.addEventListener('pointerup', this.onPointerUp)
    window.addEventListener('pointercancel', this.endDrag)
    window.addEventListener('blur', this.onWindowBlur)
    return this.dispose
  }

  private publish(hit: Hit): void {
    this.publishRow(hit?.kind === 'row' ? hit.row : null)
    this.publishPane(hit?.kind === 'pane' ? hit : null)
    this.lastHit = hit
    paintDropLine(this.dropLine, hit)
  }

  private publishRow(row: (DragRow & { mode: DropMode }) | null): void {
    if (sameDrop(row, this.dropTarget)) return
    this.dropTarget = row
    this.view.setNestTargetId(row && row.mode === 'into' ? row.id : null)
  }

  private publishPane(pane: ResolvedPaneHit | null): void {
    if (samePaneHit(pane, this.paneHit)) return
    paintPaneHit(this.paneHit, pane)
    publishPaneZonePreview(pane)
    this.paneHit = pane
    this.view.setPaneHit(pane && { kind: pane.kind, paneId: pane.paneId, zone: pane.zone })
  }

  private edgeHandlers(drag: ActiveDrag): EdgeScrollHandlers {
    return {
      onScrolled: () => this.publish(hitTest(drag.pointer.x, drag.pointer.y, drag.subjects)),
      onRunningChange: (running) =>
        running ? followDropLine(this.dropLine) : settleDropLine(this.dropLine),
    }
  }

  private armEdgeScroll(drag: ActiveDrag, scroller: HTMLElement, box: DOMRect): void {
    this.scrollSpan = { left: box.left, right: box.right }
    this.edgeScroller = createEdgeScroller(
      scroller,
      { top: box.top, height: box.height },
      this.edgeHandlers(drag),
    )
    scroller.addEventListener(WHEEL, preventDefault, { passive: false })
    this.wheelLockScroller = scroller
  }

  private ghostSources(subjects: readonly SidebarRow[], pending: PendingDrag): HTMLElement[] {
    const elements = subjects
      .map((s) => (s.id === pending.row.id ? pending.target : rowDom.elementFor(s)))
      .filter((el): el is HTMLElement => el !== null)
    return elements.length > 0 ? elements : [pending.target]
  }

  private beginDrag(e: MouseEvent): void {
    const pending = this.pending
    if (!pending) return
    this.pending = null
    tryCapturePointer(pending.target, pending.pointerId)

    const subjects = this.options.subjectsFor(pending.row.id)
    const drag: ActiveDrag = { subjects, pointer: { x: e.clientX, y: e.clientY } }
    const sources = this.ghostSources(subjects, pending)
    const scroller = this.options.scrollRef.current
    const scrollerBox = scroller?.getBoundingClientRect()
    this.grab = grabOffsetFrom(
      pending.target.getBoundingClientRect(),
      pending.startX,
      pending.startY,
    )
    const rows = this.prepareGhost(sources, pending, subjects.length)

    const canScrollEdges = scroller && scrollerBox && !this.strip
    if (canScrollEdges) this.armEdgeScroll(drag, scroller, scrollerBox)
    this.active = drag
    this.ghostOrigin = this.strip?.position(e.clientX, e.clientY) ?? {
      x: e.clientX - this.grab.dx,
      y: e.clientY - this.grab.dy,
    }
    document.documentElement.setAttribute(DRAGGING_ATTRIBUTE, '')
    window.getSelection()?.removeAllRanges()
    this.view.setGhostRows(rows)
    this.view.setDraggingIds(new Set(subjects.map((s) => s.id)))
    this.view.startDragging()
    this.publish(hitTest(e.clientX, e.clientY, subjects))
  }

  private prepareGhost(sources: HTMLElement[], pending: PendingDrag, count: number) {
    const stripEl = this.options.strip?.()
    this.strip = stripEl ? createStripDrag(stripEl, pending.target, this.grab) : null
    if (this.strip) this.grab = this.strip.grab
    return this.strip?.ghostRows() ?? cloneGhostRows(sources, count)
  }

  private abandon(): void {
    this.pending = null
    if (this.active) return this.endDrag()
    document.removeEventListener(SELECT_START, preventDefault)
  }

  private maybeBegin(pending: PendingDrag, e: MouseEvent): void {
    const travelled = Math.hypot(e.clientX - pending.startX, e.clientY - pending.startY)
    if (travelled > SIDEBAR_DRAG_THRESHOLD_PX) this.beginDrag(e)
  }

  private updateEdgeScroll(e: MouseEvent): void {
    if (withinSpan(this.scrollSpan, e.clientX)) return this.edgeScroller?.update(e.clientY)
    this.edgeScroller?.stop()
  }

  private moveGhost(e: MouseEvent): void {
    const ghost = this.ghostRef.current
    if (this.strip) return this.strip.move(e.clientX, e.clientY, ghost)
    if (!ghost) return
    ghost.style.transform = ghostTransform(e.clientX - this.grab.dx, e.clientY - this.grab.dy)
  }

  private track(drag: ActiveDrag, e: MouseEvent): void {
    drag.pointer.x = e.clientX
    drag.pointer.y = e.clientY
    const overStrip = this.strip?.inBand(e.clientX, e.clientY)
    const hit = overStrip ? null : hitTest(e.clientX, e.clientY, drag.subjects)
    this.updateEdgeScroll(e)
    this.moveGhost(e)
    this.publish(hit)
  }

  private readonly onPointerMove = (e: MouseEvent): void => {
    const idle = !this.pending && !this.active
    if (!idle && e.buttons === 0) return this.abandon()
    if (this.pending) return this.maybeBegin(this.pending, e)
    if (this.active) this.track(this.active, e)
  }

  private releaseScroll(): void {
    this.edgeScroller?.stop()
    this.edgeScroller = null
    this.scrollSpan = null
    this.wheelLockScroller?.removeEventListener(WHEEL, preventDefault)
    this.wheelLockScroller = null
  }

  private resetView(): void {
    this.view.setGhostRows(null)
    this.view.setDraggingIds(NO_IDS)
    this.view.setNestTargetId(null)
    this.view.setPaneHit(null)
    this.view.stopDragging()
  }

  private readonly endDrag = (): void => {
    this.strip?.dispose()
    this.strip = null
    this.releaseScroll()
    this.grab = { dx: 0, dy: 0 }
    document.documentElement.removeAttribute(DRAGGING_ATTRIBUTE)
    document.removeEventListener(SELECT_START, preventDefault)
    this.pending = null
    this.active = null
    this.dropTarget = null
    paintPaneHit(this.paneHit, null)
    clearDropHover()
    this.paneHit = null
    this.lastHit = null
    this.ghostOrigin = null
    this.resetView()
  }

  private dropOnStrip(drag: ActiveDrag, strip: StripDrag, x: number): void {
    const beside = strip.drop(x)
    const recents = beside?.el.querySelector('[data-sidebar-recents-row]') ?? beside?.el
    const row = recents && rowDom.read(recents)
    if (row && beside) {
      const target = { id: row.id, mode: beside.mode, inRecents: true }
      commitRowDrop(drag.subjects, target, this.options)
    }
    strip.settle(x)
  }

  private readonly onPointerUp = (e: MouseEvent): void => {
    this.pending = null
    document.removeEventListener(SELECT_START, preventDefault)
    const drag = this.active
    if (!drag) return
    suppressNextClick()
    const strip = this.strip
    if (strip?.inBand(e.clientX, e.clientY)) {
      this.dropOnStrip(drag, strip, e.clientX)
      this.endDrag()
      return
    }
    dispatchDrop(drag.subjects, e.clientX, e.clientY, this.options)
    this.endDrag()
  }

  private readonly onWindowBlur = (): void => {
    if (this.active) return this.endDrag()
    if (this.pending) this.abandon()
  }

  private readonly dispose = (): void => {
    this.edgeScroller?.stop()
    this.strip?.dispose()
    this.strip = null
    document.documentElement.removeAttribute(DRAGGING_ATTRIBUTE)
    document.removeEventListener(SELECT_START, preventDefault)
    this.wheelLockScroller?.removeEventListener(WHEEL, preventDefault)
    this.wheelLockScroller = null
    paintPaneHit(this.paneHit, null)
    clearDropHover()
    window.removeEventListener('pointermove', this.onPointerMove)
    window.removeEventListener('pointerup', this.onPointerUp)
    window.removeEventListener('pointercancel', this.endDrag)
    window.removeEventListener('blur', this.onWindowBlur)
  }
}
