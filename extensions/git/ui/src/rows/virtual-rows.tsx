import { useRef, type ReactNode } from 'react'
import { useVisibleRows } from './use-visible-rows'

interface VirtualRowsProps {
  count: number
  children(index: number): ReactNode
}

export function VirtualRows({ count, children }: VirtualRowsProps) {
  const listRef = useRef<HTMLDivElement>(null)
  const { first, last, rowHeight } = useVisibleRows(listRef, count)
  const shown = Array.from({ length: Math.min(last, count) - first }, (_, at) => first + at)
  return (
    <div ref={listRef} style={{ height: count * rowHeight }}>
      <div style={{ transform: `translateY(${first * rowHeight}px)` }}>{shown.map(children)}</div>
    </div>
  )
}
