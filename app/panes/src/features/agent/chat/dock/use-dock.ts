import { useCallback, useEffect, useRef, useState } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/chat/use-dock.ts
import { layoutHeight } from '@/lib/styling/layout-size'
import { playArrival } from '@/features/agent/chat/view/arrival-animation'
import { measureScrollbarWidth } from '@/features/agent/chat/view/scrollbar-width'
=======
import { layoutHeight } from '@/lib/styling/layout-size'
import { playArrival } from '@/features/agent/chat/view/arrival-animation'
import { measureScrollbarWidth } from '@/features/agent/chat/view/scrollbar-width'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/chat/dock/use-dock.ts

const noop = () => undefined

function dockMeasurer(
  node: HTMLDivElement,
  setHeight: (height: number) => void,
  setTop: (top: number) => void,
): () => void {
  return () => {
    const height = layoutHeight(node)
    if (height <= 0) return
    setHeight(height)
    setTop(Math.round(window.innerHeight - node.getBoundingClientRect().top))
  }
}

function observeResize(node: HTMLDivElement, onResize: () => void): ResizeObserver {
  const observer = new ResizeObserver(onResize)
  observer.observe(node)
  return observer
}

function useRemeasureOnResize(measure: { current: () => void }) {
  useEffect(() => {
    const onResize = () => measure.current()
    window.addEventListener('resize', onResize)
    return () => window.removeEventListener('resize', onResize)
  }, [measure])
}

export function useDock() {
  const [dockHeight, setDockHeight] = useState(0)
  const [dockTop, setDockTop] = useState(0)
  const [scrollbarWidth, setScrollbarWidth] = useState(0)
  useEffect(() => setScrollbarWidth(measureScrollbarWidth()), [])
  const observer = useRef<ResizeObserver | null>(null)
  const arrivalOrigin = useRef<DOMRect | null>(null)
  const measure = useRef<() => void>(noop)
  useRemeasureOnResize(measure)
  const release = useCallback(() => {
    measure.current = noop
    setDockHeight(0)
    setDockTop(0)
  }, [])
  const attach = useCallback((node: HTMLDivElement) => {
    playArrival(node, arrivalOrigin.current)
    arrivalOrigin.current = null
    const report = dockMeasurer(node, setDockHeight, setDockTop)
    measure.current = report
    report()
    observer.current = observeResize(node, report)
  }, [])
  const dockRef = useCallback(
    (node: HTMLDivElement | null) => {
      observer.current?.disconnect()
      if (!node) return release()
      attach(node)
    },
    [attach, release],
  )
  const noteArrivalOrigin = useCallback((rect: DOMRect | null) => {
    arrivalOrigin.current = rect
  }, [])
  return { dockHeight, dockTop, scrollbarWidth, dockRef, noteArrivalOrigin }
}
