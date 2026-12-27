import { useCallback, useLayoutEffect, useState, type RefObject } from 'react'
import { visibleRange } from './visible-range'

const GUESSED_HEIGHT = 26

const EVERYWHERE = { capture: true, passive: true } as const

const NOTHING = { first: 0, last: 0, rowHeight: GUESSED_HEIGHT }

type VisibleRows = typeof NOTHING

function rowHeightOf(list: HTMLElement): number {
  const block = list.firstElementChild
  if (!block?.childElementCount) return GUESSED_HEIGHT
  return block.getBoundingClientRect().height / block.childElementCount || GUESSED_HEIGHT
}

function measure(list: HTMLElement, count: number): VisibleRows {
  const rowHeight = rowHeightOf(list)
  const around = (list.parentElement ?? list).getBoundingClientRect()
  const frame = {
    top: Math.max(around.top, 0),
    bottom: Math.min(around.bottom, window.innerHeight),
  }
  const { top } = list.getBoundingClientRect()
  return { ...visibleRange(top, frame, rowHeight, count), rowHeight }
}

function isSame(left: VisibleRows, right: VisibleRows): boolean {
  const sameRows = left.first === right.first && left.last === right.last
  return sameRows && left.rowHeight === right.rowHeight
}

function followLayout(update: () => void): () => void {
  const observer = new ResizeObserver(update)
  observer.observe(document.body)
  document.addEventListener('scroll', update, EVERYWHERE)
  window.addEventListener('resize', update)
  return () => {
    observer.disconnect()
    document.removeEventListener('scroll', update, EVERYWHERE)
    window.removeEventListener('resize', update)
  }
}

export function useVisibleRows(listRef: RefObject<HTMLElement | null>, count: number): VisibleRows {
  const [rows, setRows] = useState(NOTHING)
  const update = useCallback(() => {
    if (!listRef.current) return
    const next = measure(listRef.current, count)
    setRows((current) => (isSame(current, next) ? current : next))
  }, [listRef, count])

  useLayoutEffect(update)
  useLayoutEffect(() => followLayout(update), [update])

  return rows
}
