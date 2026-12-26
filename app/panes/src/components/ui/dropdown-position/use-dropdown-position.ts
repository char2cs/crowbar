import {
  type CSSProperties,
  type RefObject,
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from 'react'

import type { AnchorAlign } from '../anchored-toast/anchor-align'
import type { AnchorSide } from '../anchored-toast/anchor-side'

const VIEWPORT_PADDING = 8
const RESIZE_REPOSITION_THRESHOLD = 2
const MIN_MAX_HEIGHT = 120
const ANCHOR_GAP = 6
const TOP = 'top'
const BOTTOM = 'bottom'
const RESIZE = 'resize'
const SCROLL = 'scroll'
const PX_PATTERN = /^(\d+(?:\.\d+)?)px$/

type CssWidth = CSSProperties['width']
type Viewport = { left: number; top: number; width: number; height: number }
type MenuSize = { width: number; height: number }
type Spaces = { above: number; below: number }
type Placement = { x: number; y: number; side: AnchorSide }

type PlaceRequest = {
  menu: HTMLDivElement
  anchorRef: RefObject<HTMLElement | null> | null
  point: { x: number; y: number } | null
  anchorSide: AnchorSide
  anchorAlign: AnchorAlign
  maxHeight: CSSProperties['maxHeight']
  width: CssWidth
  lockedRef: RefObject<number | null>
}

function getNumericMaxHeight(value: CSSProperties['maxHeight']) {
  if (typeof value === 'number') return Number.isFinite(value) ? value : null
  if (typeof value !== 'string') return null

  const match = PX_PATTERN.exec(value.trim())

  return match ? Number.parseFloat(match[1]) : null
}

function finiteOr(value: number, fallback: number) {
  return Number.isFinite(value) ? value : fallback
}

function isUsableViewport(vv: VisualViewport) {
  return Number.isFinite(vv.width) && Number.isFinite(vv.height)
}

function getViewportBounds(): Viewport {
  const vv = window.visualViewport
  const windowBounds = { left: 0, top: 0, width: window.innerWidth, height: window.innerHeight }

  if (!vv || !isUsableViewport(vv)) return windowBounds

  return {
    left: finiteOr(vv.offsetLeft, 0),
    top: finiteOr(vv.offsetTop, 0),
    width: vv.width,
    height: vv.height,
  }
}

function prepareMenu(request: PlaceRequest, maxHeight: number) {
  const { lockedRef, maxHeight: styleMaxHeight, menu } = request
  const userMaxHeight = getNumericMaxHeight(styleMaxHeight)

  menu.style.maxHeight = `${userMaxHeight == null ? maxHeight : Math.min(maxHeight, userMaxHeight)}px`

  if (request.width != null) return

  lockedRef.current ??= menu.getBoundingClientRect().width
  menu.style.width = `${lockedRef.current}px`
}

function chooseSide(preferred: AnchorSide, spaces: Spaces): AnchorSide {
  if (preferred === BOTTOM) return spaces.below >= spaces.above ? BOTTOM : TOP

  return spaces.above >= spaces.below ? TOP : BOTTOM
}

function resolveVertical(side: AnchorSide, menuHeight: number, spaces: Spaces, anchor: DOMRect) {
  const fitsBelow = menuHeight <= spaces.below || spaces.below >= spaces.above
  const fitsAbove = menuHeight <= spaces.above || spaces.above >= spaces.below
  const placeBelow = side === BOTTOM ? fitsBelow : !fitsAbove

  if (placeBelow) return { side: BOTTOM as AnchorSide, y: anchor.bottom + ANCHOR_GAP }

  return { side: TOP as AnchorSide, y: anchor.top - menuHeight - ANCHOR_GAP }
}

function placeAnchored(request: PlaceRequest, anchor: HTMLElement, vp: Viewport): Placement {
  const anchorRect = anchor.getBoundingClientRect()
  const viewportMaxHeight = Math.max(MIN_MAX_HEIGHT, vp.height - VIEWPORT_PADDING * 2)
  const below = vp.top + vp.height - anchorRect.bottom - VIEWPORT_PADDING
  const spaces = { above: anchorRect.top - vp.top - VIEWPORT_PADDING, below }
  const side = chooseSide(request.anchorSide, spaces)
  const availableHeight = side === BOTTOM ? spaces.below : spaces.above

  prepareMenu(request, Math.max(MIN_MAX_HEIGHT, Math.min(viewportMaxHeight, availableHeight)))

  const menuRect = request.menu.getBoundingClientRect()
  const x = request.anchorAlign === 'end' ? anchorRect.right - menuRect.width : anchorRect.left

  return { x, ...resolveVertical(side, menuRect.height, spaces, anchorRect) }
}

function placeAtPoint(request: PlaceRequest, point: { x: number; y: number }, vp: Viewport) {
  prepareMenu(request, Math.max(MIN_MAX_HEIGHT, vp.height - VIEWPORT_PADDING * 2))

  const menuRect = request.menu.getBoundingClientRect()
  const overflowsX = point.x + menuRect.width > vp.left + vp.width - VIEWPORT_PADDING
  const overflowsY = point.y + menuRect.height > vp.top + vp.height - VIEWPORT_PADDING

  return {
    x: overflowsX ? point.x - menuRect.width : point.x,
    y: overflowsY ? point.y - menuRect.height : point.y,
    side: BOTTOM as AnchorSide,
  }
}

function commitPlacement(menu: HTMLDivElement, vp: Viewport, placement: Placement) {
  const menuRect = menu.getBoundingClientRect()
  const maxX = vp.left + vp.width - menuRect.width - VIEWPORT_PADDING
  const maxY = vp.top + vp.height - menuRect.height - VIEWPORT_PADDING
  const x = Math.max(vp.left + VIEWPORT_PADDING, Math.min(placement.x, maxX))
  const y = Math.max(vp.top + VIEWPORT_PADDING, Math.min(placement.y, maxY))

  menu.style.left = `${Math.round(x)}px`
  menu.style.top = `${Math.round(y)}px`

  return placement.side
}

function placeMenu(request: PlaceRequest) {
  const { menu, point } = request
  const anchor = request.anchorRef?.current
  const vp = getViewportBounds()

  if (anchor) return commitPlacement(menu, vp, placeAnchored(request, anchor, vp))
  if (point) return commitPlacement(menu, vp, placeAtPoint(request, point, vp))

  return null
}

function hasMeaningfulResize(previous: MenuSize | null, next: MenuSize) {
  if (!previous) return true

  const widthDelta = Math.abs(next.width - previous.width)
  const heightDelta = Math.abs(next.height - previous.height)

  return widthDelta >= RESIZE_REPOSITION_THRESHOLD || heightDelta >= RESIZE_REPOSITION_THRESHOLD
}

function handleMenuResize(
  entries: ResizeObserverEntry[],
  sizeRef: RefObject<MenuSize | null>,
  reposition: VoidFunction,
) {
  const entry = entries[0]

  if (!entry) return

  const { width, height } = entry.contentRect
  const previous = sizeRef.current

  sizeRef.current = { width, height }

  if (hasMeaningfulResize(previous, { width, height })) reposition()
}

function subscribePositionEvents(reposition: VoidFunction) {
  const viewport = window.visualViewport

  window.addEventListener(RESIZE, reposition)
  window.addEventListener(SCROLL, reposition, true)
  viewport?.addEventListener(RESIZE, reposition)
  viewport?.addEventListener(SCROLL, reposition)

  return () => {
    window.removeEventListener(RESIZE, reposition)
    window.removeEventListener(SCROLL, reposition, true)
    viewport?.removeEventListener(RESIZE, reposition)
    viewport?.removeEventListener(SCROLL, reposition)
  }
}

function observeMenu(
  menu: HTMLDivElement | null,
  sizeRef: RefObject<MenuSize | null>,
  reposition: VoidFunction,
) {
  const observer = new ResizeObserver((entries) => handleMenuResize(entries, sizeRef, reposition))

  if (menu) observer.observe(menu)

  const unsubscribe = subscribePositionEvents(reposition)

  return () => {
    observer.disconnect()
    unsubscribe()
  }
}

type PositionState = {
  lockedRef: RefObject<number | null>
  setIsPositioned: (positioned: boolean) => void
}

type LifecycleInput = {
  isOpen: boolean
  menuRef: RefObject<HTMLDivElement | null>
  positionMenu: VoidFunction
  contentKey: unknown
  width: CssWidth
  state: PositionState
}

function releaseMenu(menu: HTMLDivElement | null, width: CssWidth, reset: VoidFunction) {
  reset()

  if (menu && width == null) menu.style.width = ''
}

function usePositionLifecycle(input: LifecycleInput) {
  const { contentKey, isOpen, menuRef, positionMenu, state, width } = input
  const { lockedRef, setIsPositioned } = state
  const sizeRef = useRef<MenuSize | null>(null)
  const reset = useCallback(() => {
    lockedRef.current = null
    sizeRef.current = null
    setIsPositioned(false)
  }, [lockedRef, setIsPositioned])

  useLayoutEffect(() => {
    if (!isOpen) return
    positionMenu()
  }, [isOpen, positionMenu, contentKey])

  useEffect(() => {
    if (!isOpen) return
    const menu = menuRef.current
    return () => releaseMenu(menu, width, reset)
  }, [isOpen, width, menuRef, reset])

  useEffect(() => {
    if (!isOpen) return
    return observeMenu(menuRef.current, sizeRef, positionMenu)
  }, [isOpen, positionMenu, menuRef])
}

export function useDropdownPosition({
  isOpen,
  menuRef,
  anchorRef,
  anchorSide,
  anchorAlign,
  point,
  style,
  contentKey,
}: {
  isOpen: boolean
  menuRef: RefObject<HTMLDivElement | null>
  anchorRef: RefObject<HTMLElement | null> | null
  anchorSide: AnchorSide
  anchorAlign: AnchorAlign
  point: { x: number; y: number } | null
  style?: CSSProperties
  contentKey: unknown
}) {
  const maxHeight = style?.maxHeight
  const width = style?.width
  const lockedRef = useRef<number | null>(null)
  const [resolvedSide, setResolvedSide] = useState<AnchorSide>(BOTTOM)
  const [isPositioned, setIsPositioned] = useState(false)

  const target = useMemo(
    () => ({ anchorRef, anchorSide, anchorAlign, point, maxHeight, width }),
    [anchorRef, anchorSide, anchorAlign, point, maxHeight, width],
  )
  const positionMenu = useCallback(() => {
    const menu = menuRef.current
    if (!menu) return
    const side = placeMenu({ ...target, menu, lockedRef })
    if (!side) return
    setResolvedSide(side)
    setIsPositioned(true)
  }, [target, menuRef])

  const state = { lockedRef, setIsPositioned }

  usePositionLifecycle({ contentKey, isOpen, menuRef, positionMenu, state, width })

  return { resolvedSide, isPositioned }
}
