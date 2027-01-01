import { useCallback, useEffect, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import { layoutHeight } from '@/lib/styling/layout-size'
import { tellMessageBoxRoom } from '@/features/agent/chat/dock/message-box-room'
import { playArrival } from '@/features/agent/chat/view/arrival-animation'
import { watchScrollbarWidth } from '@/features/agent/chat/view/scrollbar-width'

const noop = () => undefined

function dockMeasurer(node: HTMLDivElement, setHeight: (height: number) => void): () => void {
  return () => {
    if (node.offsetHeight <= 0) return
    setHeight(layoutHeight(node))
  }
}

function watchDock(node: HTMLDivElement, setHeight: (height: number) => void) {
  const measure = dockMeasurer(node, setHeight)
  measure()
  const observer = new ResizeObserver(() => flushSync(measure))
  observer.observe(node)
  return { measure, observer }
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
  const [scrollbarWidth, setScrollbarWidth] = useState(0)
  useEffect(() => watchScrollbarWidth(setScrollbarWidth), [])
  const observer = useRef<ResizeObserver | null>(null)
  const arrivalOrigin = useRef<DOMRect | null>(null)
  const measure = useRef<() => void>(noop)
  const forgetRoom = useRef<(() => void) | undefined>(undefined)
  useRemeasureOnResize(measure)
  const release = useCallback(() => {
    measure.current = noop
    setDockHeight(0)
  }, [])
  const attach = useCallback((node: HTMLDivElement) => {
    playArrival(node, arrivalOrigin.current)
    arrivalOrigin.current = null
    const dock = watchDock(node, setDockHeight)
    measure.current = dock.measure
    observer.current = dock.observer
    forgetRoom.current = tellMessageBoxRoom(node)
  }, [])
  const dockRef = useCallback(
    (node: HTMLDivElement | null) => {
      observer.current?.disconnect()
      forgetRoom.current?.()
      if (!node) return release()
      attach(node)
    },
    [attach, release],
  )
  const noteArrivalOrigin = useCallback((rect: DOMRect | null) => {
    arrivalOrigin.current = rect
  }, [])
  return { dockHeight, scrollbarWidth, dockRef, noteArrivalOrigin }
}
