import { useEffect, useEffectEvent, useMemo, useRef, useState, type ContextType } from 'react'
import type { DragEndEvent, DragMoveEvent, DragStartEvent } from '@dnd-kit/core'
import type { TreeDropTargets } from '@/components/sidebar/drop/tree-drop-targets'
import { dropModeAt } from '@/components/tree-dnd/policy/drop-core'
import type { PageIntent } from '@/features/window/native-chrome/chrome/page-intent'
import type { DragContext } from '@/features/window/row-drag/draggable-row'
import { MENU_DWELL_MS, rowTouch, type RowTouch } from '@/features/window/row-drag/row-touch'
import { postToShell } from '@/lib/shell/shell-page-bridge'

type Hit = NonNullable<ContextType<typeof DragContext>['hit']>

interface Held {
  id: string
  rowId: string
  menuOnly: boolean
  node: HTMLElement
  startX: number
}

interface Point {
  x: number
  y: number
}

const CHANNEL = 'sidebar'
const IDLE: RowTouch = 'idle'
const DRAG: RowTouch = 'drag'
const ARMED: RowTouch = 'armed'

const post = (intent: PageIntent) => postToShell<PageIntent>(CHANNEL, intent)

const touchOf = (event: Event) => ('touches' in event ? (event as TouchEvent).touches[0] : null)

function pointOf(event: DragMoveEvent, startX: number): Point | null {
  const y = touchOf(event.activatorEvent)?.clientY
  return y === undefined ? null : { x: startX + event.delta.x, y: y + event.delta.y }
}

function rowUnder({ x, y }: Point): HTMLElement | null {
  for (const at of document.elementsFromPoint(x, y)) {
    if (at.closest('[data-drag-overlay], [data-menu-only]')) continue
    const row = at.closest<HTMLElement>('[data-sidebar-row-id]')
    if (row) return row
  }
  return null
}

function hitAt(point: Point, drop: TreeDropTargets | null): Hit | null {
  const el = rowUnder(point)
  const id = el?.getAttribute('data-sidebar-row-id')
  const target = id ? drop?.targets[id] : undefined
  if (!el || !id) return null
  if (!target) return null
  const { top, height } = el.getBoundingClientRect()
  const ratio = height ? (point.y - top) / height : 0.5
  const mode = dropModeAt(ratio, target.modes, target.band)
  return mode ? { id, mode } : null
}

function heldBy(event: DragStartEvent): Held | null {
  const start = event.activatorEvent
  const node = (start.target as Element | null)?.closest<HTMLElement>('[data-held-row]')
  if (!node) return null
  const { rowId, menuOnly } = event.active.data.current as { rowId: string; menuOnly: boolean }
  const startX = touchOf(start)?.clientX ?? 0
  return { id: String(event.active.id), rowId, menuOnly, node, startX }
}

function finish(rowId: string, hit: Hit | null): void {
  const position = hit && { targetId: hit.id, position: hit.mode }
  post(position ? { type: 'moveRow', rowId, ...position } : { type: 'dragRow', rowId: null })
  post({ type: 'rowDrag', active: false })
}

function useMenuDwell(
  touch: RowTouch,
  setTouch: (next: RowTouch) => void,
  openMenu: () => void,
): void {
  const dwelt = useEffectEvent(() => {
    setTouch(rowTouch(ARMED, { type: 'dwell' }))
    openMenu()
  })
  useEffect(() => {
    if (touch !== ARMED) return
    const dwell = setTimeout(dwelt, MENU_DWELL_MS)
    return () => clearTimeout(dwell)
  }, [touch])
}

function useAnnouncedLift(lifted: string | null): void {
  useEffect(() => {
    if (!lifted) return
    post({ type: 'rowDrag', active: true })
    post({ type: 'dragRow', rowId: lifted })
  }, [lifted])
}

function useHitUnderFinger(touch: RowTouch, drop: TreeDropTargets | null) {
  const [hit, setHit] = useState<Hit | null>(null)
  const finger = useRef<Point | null>(null)
  useEffect(() => {
    if (touch === DRAG && finger.current) setHit(hitAt(finger.current, drop))
  }, [drop, touch])
  const follow = (point: Point | null) => {
    finger.current = point
    setHit(point && hitAt(point, drop))
  }
  return { hit, follow }
}

export function useRowDrag(
  drop: TreeDropTargets | null,
  onMenu: (rowId: string, node: HTMLElement) => void,
) {
  const [held, setHeld] = useState<Held | null>(null)
  const [touch, setTouch] = useState<RowTouch>(IDLE)
  const claimed = touch === DRAG
  const lifted = claimed ? (held?.rowId ?? null) : null
  const { hit, follow } = useHitUnderFinger(touch, drop)
  const state = useMemo(() => ({ hit, claimed }), [hit, claimed])

  useMenuDwell(touch, setTouch, () => {
    if (held) onMenu(held.rowId, held.node)
  })
  useAnnouncedLift(lifted)

  const end = (moved: Hit | null) => {
    setHeld(null)
    setTouch(rowTouch(touch, { type: 'release' }))
    follow(null)
    if (lifted) finish(lifted, moved)
  }

  const onDragStart = (event: DragStartEvent) => {
    const next = heldBy(event)
    if (!next) return
    setHeld(next)
    setTouch(rowTouch(IDLE, { type: 'hold' }))
  }

  const onDragMove = (event: DragMoveEvent) => {
    const moved = rowTouch(touch, { type: 'move', dx: event.delta.x, dy: event.delta.y })
    const owner = held?.menuOnly && moved === DRAG ? IDLE : moved
    setTouch(owner)
    if (owner === DRAG) follow(pointOf(event, held?.startX ?? 0))
  }

  const onDragEnd = (_: DragEndEvent) => end(hit)
  const onDragCancel = () => end(null)
  return { state, lifted, handlers: { onDragStart, onDragMove, onDragEnd, onDragCancel } }
}
