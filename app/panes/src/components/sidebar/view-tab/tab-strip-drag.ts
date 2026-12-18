import { createEdgeScroller } from '@/components/layout/edge-scroll/edge-scroll'
import type { EdgeScroller } from '@/components/layout/edge-scroll/edge-scroller'
import { cloneGhostTab, ghostTransform } from '@/components/layout/drag-ghost/drag-ghost'
import type { GhostRows } from '@/components/layout/drag-ghost/ghost-rows'
import type { GrabOffset } from '@/components/layout/drag-ghost/grab-offset'
import type { StripDrag } from './strip-drag'

interface StripBox {
  left: number
  right: number
  top: number
  bottom: number
}

interface TabSlot {
  left: number
  width: number
}

interface Point {
  x: number
  y: number
}

interface StripGeometry {
  tabs: HTMLElement[]
  external: boolean
  from: number
  box: StripBox & { height: number }
  scroll0: number
  slots: TabSlot[]
  lowest: number
  highest: number
  shell: DOMRect
  margin: number
  inset: number
  pitch: number
  width: number
  grab: GrabOffset
}

const BESIDE = { before: 'before', after: 'after' } as const

type BesideMode = (typeof BESIDE)[keyof typeof BESIDE]

const SLIDE_MS = 150

export const FALLBACK_TAB_PX = 160

const PINNED_PITCH_EXTRA_PX = 4

const HYSTERESIS_PX = 6

const IDENTITY = /^translate\(0(px)?, 0(px)?\)$/

const distanceOutside = (v: number, lo: number, hi: number) =>
  v < lo ? lo - v : v > hi ? v - hi : 0

function clampTabLeft(pointerX: number, grabDx: number, width: number, box: StripBox) {
  return Math.max(box.left, Math.min(pointerX - grabDx, box.right - width))
}

function targetIndex(slots: readonly TabSlot[], from: number, left: number, right: number): number {
  let index = from
  slots.forEach((slot, i) => {
    const mid = slot.left + slot.width / 2
    if (i < from && left < mid) index -= 1
    if (i > from && right > mid) index += 1
  })
  return index
}

function slideOffsets(count: number, from: number, to: number, pitch: number): number[] {
  return Array.from({ length: count }, (_, i) => {
    if (i === from) return 0
    if (i > from && i <= to) return -pitch
    if (i < from && i >= to) return pitch
    return 0
  })
}

function dropBeside(
  count: number,
  from: number,
  to: number,
): { index: number; mode: BesideMode } | null {
  if (to === from) return null
  const others = Array.from({ length: count }, (_, i) => i).filter((i) => i !== from)
  return to < others.length
    ? { index: others[to], mode: BESIDE.before }
    : { index: others[others.length - 1], mode: BESIDE.after }
}

function gapOffsets(count: number, to: number, pitch: number): number[] {
  return Array.from({ length: count }, (_, i) => (i >= to ? pitch : 0))
}

function insertIndex(slots: readonly TabSlot[], centerX: number): number {
  return slots.filter((slot) => slot.left + slot.width <= centerX).length
}

const shellOf = (tab: HTMLElement) => tab.firstElementChild ?? tab

function glide(el: HTMLElement): void {
  const inPlace = el.style.transform === '' || IDENTITY.test(el.style.transform)
  el.style.transition = inPlace ? '' : `transform ${SLIDE_MS}ms ease-out`
  el.style.transform = ''
  if (inPlace) return
  const done = (e: Event) => {
    if (e.target !== el || (e as TransitionEvent).propertyName !== 'transform') return
    el.style.transition = ''
    el.removeEventListener('transitionend', done)
  }
  el.addEventListener('transitionend', done)
}

function pinnedRange(tabs: HTMLElement[], subjectIndex: number | null) {
  const pinnedCount = tabs.filter((tab) => tab.hasAttribute('data-pinned')).length
  const pinnedSubject = subjectIndex !== null && subjectIndex < pinnedCount
  return {
    pinnedCount,
    lowest: pinnedSubject ? 0 : pinnedCount,
    highest: pinnedSubject ? pinnedCount - 1 : tabs.length - 1,
  }
}

function joinedPitch(tab: HTMLElement, stripWidth: number, tabCount: number): number | null {
  const bounds = getComputedStyle(tab)
  const lo = parseFloat(bounds.minWidth)
  const hi = parseFloat(bounds.maxWidth)
  if (!Number.isFinite(lo) || !Number.isFinite(hi)) return null
  return Math.min(hi, Math.max(lo, stripWidth / (tabCount + 1)))
}

function stripBox(stripRect: DOMRect, tabRect: DOMRect) {
  return {
    left: stripRect.left,
    right: stripRect.right,
    top: tabRect.top,
    bottom: tabRect.top + tabRect.height,
    height: tabRect.height,
  }
}

function tabSlots(tabs: HTMLElement[]): TabSlot[] {
  return tabs.map((tab) => {
    const r = tab.getBoundingClientRect()
    return { left: r.left, width: r.width }
  })
}

interface SizingInput {
  tabs: HTMLElement[]
  model: number
  external: boolean
  pinnedCount: number
  stripWidth: number
  slotWidth: number
  inset: number
}

function tabSizing(input: SizingInput): { pitch: number; width: number } {
  const { tabs, model, external, pinnedCount, stripWidth, slotWidth, inset } = input
  const modelIsPinned = external && pinnedCount === tabs.length
  const joined =
    external && !modelIsPinned ? joinedPitch(tabs[model], stripWidth, tabs.length) : null
  const fallbackPitch = modelIsPinned ? FALLBACK_TAB_PX + PINNED_PITCH_EXTRA_PX : slotWidth
  const pitch = joined ?? fallbackPitch
  return { pitch, width: modelIsPinned ? FALLBACK_TAB_PX : pitch - 2 * inset }
}

interface GrabInput {
  external: boolean
  width: number
  shell: DOMRect
  subjectRect: DOMRect
  pressed: GrabOffset
}

function grabFor({ external, width, shell, subjectRect, pressed }: GrabInput): GrabOffset {
  if (external) return { dx: width / 2, dy: shell.height / 2 }
  return {
    dx: pressed.dx + subjectRect.left - shell.left,
    dy: pressed.dy + subjectRect.top - shell.top,
  }
}

function measureStrip(
  strip: HTMLElement,
  subject: HTMLElement,
  pressed: GrabOffset,
): StripGeometry | null {
  const tabs = Array.from(strip.children).filter((c): c is HTMLElement => c instanceof HTMLElement)
  if (tabs.length === 0) return null
  const index = tabs.findIndex((tab) => tab.contains(subject))
  const external = index < 0
  const from = external ? tabs.length : index
  const stripRect = strip.getBoundingClientRect()
  const box = stripBox(stripRect, tabs[0].getBoundingClientRect())
  const slots = tabSlots(tabs)
  const { pinnedCount, lowest, highest } = pinnedRange(tabs, external ? null : from)
  const model = external ? Math.min(pinnedCount, tabs.length - 1) : from
  const shell = shellOf(tabs[model]).getBoundingClientRect()
  const subjectRect = subject.getBoundingClientRect()
  const inset = shell.left - slots[model].left
  const stripWidth = stripRect.width
  const slotWidth = slots[model].width
  const sizingInput = { tabs, model, external, pinnedCount, stripWidth, slotWidth, inset }
  const { pitch, width } = tabSizing(sizingInput)
  const grab = grabFor({ external, width, shell, subjectRect, pressed })
  const scroll0 = strip.scrollLeft
  const margin = box.height
  return {
    tabs,
    external,
    from,
    box,
    scroll0,
    slots,
    lowest,
    highest,
    shell,
    margin,
    inset,
    pitch,
    width,
    grab,
  }
}

class StripDragController implements StripDrag {
  readonly grab: GrabOffset
  private readonly strip: HTMLElement
  private readonly geometry: StripGeometry
  private readonly edgeScroller: EdgeScroller
  private current: number
  private shown = -1
  private hidden = false
  private ghostAt: Point | null = null
  private settling: HTMLElement | null = null
  private last: { x: number; y: number; ghost: HTMLElement | null } | null = null

  constructor(strip: HTMLElement, geometry: StripGeometry) {
    this.strip = strip
    this.geometry = geometry
    this.grab = geometry.grab
    this.current = geometry.from
    this.edgeScroller = createEdgeScroller(
      strip,
      { left: geometry.box.left, width: geometry.box.right - geometry.box.left },
      { onScrolled: () => undefined },
    )
    strip.addEventListener('scroll', this.onScroll)
    for (const tab of geometry.tabs) tab.style.transition = `transform ${SLIDE_MS}ms ease-out`
  }

  private readonly onScroll = (): void => {
    if (this.last) this.move(this.last.x, this.last.y, this.last.ghost)
  }

  private slotsNow(): TabSlot[] {
    const shift = this.strip.scrollLeft - this.geometry.scroll0
    return this.geometry.slots.map((s) => ({ ...s, left: s.left - shift }))
  }

  private outside(x: number, y: number): number {
    const { box } = this.geometry
    return Math.max(
      distanceOutside(x, box.left, box.right),
      distanceOutside(y, box.top, box.bottom),
    )
  }

  inBand(x: number, y: number): boolean {
    return this.outside(x, y) <= this.geometry.margin
  }

  private reach(first: number, last: number): StripBox {
    const { box, external, width, inset } = this.geometry
    const half = width / 2
    const left = external
      ? Math.max(first, box.left - half) + inset
      : Math.max(box.left, first) + inset
    const right = external
      ? Math.min(last, box.right - half) + inset + width
      : Math.min(box.right, last) - inset
    return { ...box, left, right }
  }

  private leftFor(x: number): number {
    const now = this.slotsNow()
    const end = now[this.geometry.highest]
    const start = now[this.geometry.lowest] ?? end
    const first = this.geometry.lowest < now.length ? start.left : start.left + start.width
    const last = end.left + end.width
    return clampTabLeft(x, this.geometry.grab.dx, this.geometry.width, this.reach(first, last))
  }

  private indexAt(x: number, shift: number): number {
    const left = this.leftFor(x + shift)
    if (this.geometry.external) return insertIndex(this.slotsNow(), left + this.geometry.width / 2)
    return targetIndex(this.slotsNow(), this.geometry.from, left, left + this.geometry.width)
  }

  private indexFor(x: number): number {
    const lo = this.indexAt(x, -HYSTERESIS_PX)
    const hi = this.indexAt(x, HYSTERESIS_PX)
    this.current = Math.min(Math.max(this.current, lo), hi)
    return this.current
  }

  private paintSlide(to: number): void {
    if (to === this.shown) return
    this.shown = to
    const { tabs, external, from, pitch } = this.geometry
    const offsets = external
      ? gapOffsets(tabs.length, to, pitch)
      : slideOffsets(tabs.length, from, to, pitch)
    tabs.forEach((tab, i) => {
      tab.style.transform = offsets[i] === 0 ? '' : `translateX(${offsets[i]}px)`
    })
  }

  position(x: number, y: number): Point {
    const pinned = { x: this.leftFor(x), y: this.geometry.shell.top }
    const k = Math.min(1, this.outside(x, y) / this.geometry.margin)
    return {
      x: pinned.x + (x - this.geometry.grab.dx - pinned.x) * k,
      y: pinned.y + (y - this.geometry.grab.dy - pinned.y) * k,
    }
  }

  ghostRows(): GhostRows {
    const { external, width, shell, tabs, from } = this.geometry
    if (external) return { nodes: [], width, height: shell.height, count: 1 }
    return cloneGhostTab(shellOf(tabs[from]) as HTMLElement)
  }

  move(x: number, y: number, ghost: HTMLElement | null): void {
    this.last = { x, y, ghost }
    const { external, tabs, from } = this.geometry
    const now = this.inBand(x, y)
    if (now) this.edgeScroller.update(x)
    if (!now) this.edgeScroller.stop()
    if (!external && now !== this.hidden) tabs[from].style.visibility = now ? 'hidden' : ''
    this.hidden = now
    this.paintSlide(now ? this.indexFor(x) : from)
    if (!now) this.current = from
    this.ghostAt = this.position(x, y)
    if (ghost) ghost.style.transform = ghostTransform(this.ghostAt.x, this.ghostAt.y)
  }

  drop(x: number): { el: HTMLElement; mode: BesideMode } | null {
    const { tabs, external, from } = this.geometry
    const to = this.indexFor(x)
    if (external && to < tabs.length) return { el: tabs[to], mode: BESIDE.before }
    if (external) return { el: tabs[tabs.length - 1], mode: BESIDE.after }
    const beside = dropBeside(tabs.length, from, to)
    return beside && { el: tabs[beside.index], mode: beside.mode }
  }

  private settleNewTab(x: number, at: Point): void {
    const { tabs, inset, shell } = this.geometry
    const to = this.indexFor(x)
    const slot = this.slotsNow()[Math.min(to, tabs.length - 1)]
    const finalLeft = (to < tabs.length ? slot.left : slot.left + slot.width) + inset
    const known = new Set<Element>(tabs)
    const watch = new MutationObserver(() => {
      const added = Array.from(this.strip.children).find((c) => !known.has(c))
      if (!(added instanceof HTMLElement)) return
      watch.disconnect()
      added.style.transition = 'none'
      added.style.transform = `translate(${at.x - finalLeft}px, ${at.y - shell.top}px)`
      requestAnimationFrame(() => glide(added))
    })
    watch.observe(this.strip, { childList: true })
    requestAnimationFrame(() => watch.disconnect())
  }

  private settleExisting(x: number, at: Point): void {
    const { tabs, from, inset, shell } = this.geometry
    const slot = this.slotsNow()[this.indexFor(x)]
    const tab = tabs[from]
    tab.style.transition = 'none'
    tab.style.transform = `translate(${at.x - slot.left - inset}px, ${at.y - shell.top}px)`
    this.settling = tab
    requestAnimationFrame(() => glide(tab))
  }

  settle(x: number): void {
    const at = this.ghostAt
    if (!at) return
    if (this.geometry.external) return this.settleNewTab(x, at)
    this.settleExisting(x, at)
  }

  dispose(): void {
    this.edgeScroller.stop()
    this.strip.removeEventListener('scroll', this.onScroll)
    for (const tab of this.geometry.tabs) this.resetTab(tab)
    if (!this.geometry.external) this.geometry.tabs[this.geometry.from].style.visibility = ''
  }

  private resetTab(tab: HTMLElement): void {
    if (tab === this.settling) return
    tab.style.transition = ''
    tab.style.transform = ''
  }
}

export function createStripDrag(
  strip: HTMLElement,
  subject: HTMLElement,
  pressed: GrabOffset,
): StripDrag | null {
  const geometry = measureStrip(strip, subject, pressed)
  return geometry && new StripDragController(strip, geometry)
}
