import { useCallback, useEffect, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import { layoutHeight } from '@/lib/layout-size'
import { playArrival } from '@/features/agent/chat/lib/arrival-animation'
import { measureScrollbarWidth } from '@/features/agent/chat/lib/scrollbar-width'

export function useDock() {
  const [dockHeight, setDockHeight] = useState(0)
  const [dockTop, setDockTop] = useState(0)
  const [scrollbarWidth, setScrollbarWidth] = useState(0)
  useEffect(() => setScrollbarWidth(measureScrollbarWidth()), [])
  const observer = useRef<ResizeObserver | null>(null)
  const arrivalOrigin = useRef<DOMRect | null>(null)
  const measure = useRef<() => void>(() => {})
  useEffect(() => {
    const onResize = () => measure.current()
    window.addEventListener('resize', onResize)
    return () => window.removeEventListener('resize', onResize)
  }, [])
  const dockRef = useCallback((node: HTMLDivElement | null) => {
    observer.current?.disconnect()
    if (!node) {
      measure.current = () => {}
      setDockHeight(0)
      setDockTop(0)
      return
    }
    playArrival(node, arrivalOrigin.current)
    arrivalOrigin.current = null
    const report = () => {
      const height = layoutHeight(node)
      if (height > 0) setDockHeight(height)
      if (height > 0) setDockTop(Math.round(window.innerHeight - node.getBoundingClientRect().top))
    }
    measure.current = report
    report()
    const next = new ResizeObserver(() => flushSync(report))
    // react-doctor-disable-next-line react-doctor/effect-needs-cleanup -- a ref callback: the null call above disconnects it
    next.observe(node)
    observer.current = next
  }, [])
  const noteArrivalOrigin = useCallback((rect: DOMRect | null) => {
    arrivalOrigin.current = rect
  }, [])
  return { dockHeight, dockTop, scrollbarWidth, dockRef, noteArrivalOrigin }
}
