import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  type PointerEvent,
  type RefObject,
} from 'react'
import { useVirtualizer, type Virtualizer } from '@tanstack/react-virtual'
import type { ConsoleEntry } from '@/features/console/lib/dock/console-entry'
import { EntryRow } from './entry-row'

const ESTIMATED_ROW = 20

const OVERSCAN_ROWS = 15

const FOLLOW_SLACK = 32

const USER_SCROLL_WINDOW_MS = 250

function useUserActivity() {
  const active = useRef(false)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const clearTimer = useCallback(() => {
    if (timer.current !== null) clearTimeout(timer.current)
  }, [])
  const release = useCallback(() => {
    active.current = false
  }, [])
  const mark = useCallback(() => {
    active.current = true
    clearTimer()
    timer.current = setTimeout(release, USER_SCROLL_WINDOW_MS)
  }, [clearTimer, release])
  const onPointerDown = useCallback(
    (event: PointerEvent<HTMLDivElement>) => {
      if (event.target === event.currentTarget) mark()
    },
    [mark],
  )
  useEffect(() => clearTimer, [clearTimer])
  return { active, mark, onPointerDown }
}

function pinToEnd(el: HTMLElement, following: RefObject<boolean>) {
  return () => {
    if (following.current) el.scrollTop = el.scrollHeight
  }
}

interface FollowTailOptions {
  scroller: RefObject<HTMLDivElement | null>
  count: number
  total: number
  expandedId: number | null
  open: boolean
}

function useFollowTail({ scroller, count, total, expandedId, open }: FollowTailOptions) {
  const following = useRef(true)
  const user = useUserActivity()

  const onScroll = useCallback(() => {
    const el = scroller.current
    if (!el || !user.active.current) return
    following.current = el.scrollHeight - el.scrollTop - el.clientHeight < FOLLOW_SLACK
  }, [scroller, user.active])

  useLayoutEffect(() => {
    if (!open) return
    following.current = true
    scroller.current?.focus({ preventScroll: true })
  }, [open, scroller])

  useLayoutEffect(() => {
    const el = scroller.current
    const stale = !following.current || count === 0
    if (!el || stale) return
    const pin = pinToEnd(el, following)
    pin()
    const frame = requestAnimationFrame(pin)
    return () => cancelAnimationFrame(frame)
  }, [count, total, expandedId, open, scroller])

  useEffect(() => {
    const el = scroller.current
    if (!el || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(pinToEnd(el, following))
    observer.observe(el)
    return () => observer.disconnect()
  }, [scroller])

  return { onScroll, user }
}

interface VirtualRowsProps {
  virtualizer: Virtualizer<HTMLDivElement, Element>
  entries: readonly ConsoleEntry[]
  expandedId: number | null
  onToggle: (id: number) => void
}

function useRowVirtualizer(
  entries: readonly ConsoleEntry[],
  scroller: RefObject<HTMLDivElement | null>,
) {
  const virtualizer = useVirtualizer({
    count: entries.length,
    getScrollElement: () => scroller.current,
    estimateSize: () => ESTIMATED_ROW,
    overscan: OVERSCAN_ROWS,
    getItemKey: (index) => entries[index].id,
  })
  virtualizer.shouldAdjustScrollPositionOnItemSizeChange = () => false
  return virtualizer
}

function VirtualRows({ virtualizer, entries, expandedId, onToggle }: VirtualRowsProps) {
  return virtualizer.getVirtualItems().map((item) => (
    <div
      key={item.key}
      data-index={item.index}
      ref={virtualizer.measureElement}
      className="absolute top-0 left-0 w-full"
      style={{ transform: `translateY(${item.start}px)` }}
    >
      <EntryRow
        entry={entries[item.index]}
        expanded={entries[item.index].id === expandedId}
        onToggle={onToggle}
      />
    </div>
  ))
}

interface ConsoleLogProps {
  entries: readonly ConsoleEntry[]
  expandedId: number | null
  onToggle: (id: number) => void
  open: boolean
}

export function ConsoleLog({ entries, expandedId, onToggle, open }: ConsoleLogProps) {
  const scroller = useRef<HTMLDivElement>(null)
  const virtualizer = useRowVirtualizer(entries, scroller)
  const total = virtualizer.getTotalSize()
  const tail = useFollowTail({ scroller, count: entries.length, total, expandedId, open })
  const { mark, onPointerDown } = tail.user

  return (
    <div
      ref={scroller}
      onScroll={tail.onScroll}
      onWheel={mark}
      onTouchMove={mark}
      onKeyDown={mark}
      onPointerDown={onPointerDown}
      tabIndex={0}
      data-slot="console-log"
      data-selectable
      role="log"
      aria-live="off"
      aria-label="Daemon log"
      className="focus-visible:ring-ring min-h-0 flex-1 overflow-y-auto py-2 outline-none focus-visible:ring-2 focus-visible:ring-inset"
    >
      <div className="relative w-full" style={{ height: total }}>
        <VirtualRows
          virtualizer={virtualizer}
          entries={entries}
          expandedId={expandedId}
          onToggle={onToggle}
        />
      </div>
    </div>
  )
}
