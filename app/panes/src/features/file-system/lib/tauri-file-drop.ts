import { useEffect, useRef, useSyncExternalStore } from 'react'
import type { RefObject } from 'react'
import { isTauri } from '@/lib/crowbar-bridge'

interface TauriDropPosition {
  x: number
  y: number
}

function pointInRect(position: TauriDropPosition, rect: DOMRect): boolean {
  return (
    position.x >= rect.left &&
    position.x <= rect.right &&
    position.y >= rect.top &&
    position.y <= rect.bottom
  )
}

interface RegisteredConsumer {
  containerRef: RefObject<HTMLElement | null>
  onDrop: (paths: string[]) => void
}

const consumers = new Set<RegisteredConsumer>()

interface Hit {
  consumer: RegisteredConsumer
  el: HTMLElement
}

function areaOf(el: HTMLElement): number {
  const rect = el.getBoundingClientRect()
  return Math.max(0, rect.right - rect.left) * Math.max(0, rect.bottom - rect.top)
}

function pickBySpecificity(hits: Hit[]): RegisteredConsumer | undefined {
  if (hits.length === 0) return undefined
  return hits.reduce((champion, candidate) => {
    if (champion.el.contains(candidate.el)) return candidate
    if (candidate.el.contains(champion.el)) return champion
    return areaOf(candidate.el) < areaOf(champion.el) ? candidate : champion
  }).consumer
}

function hitsWhere(inside: (el: HTMLElement) => boolean): Hit[] {
  const hits: Hit[] = []
  for (const consumer of consumers) {
    const el = consumer.containerRef.current
    if (el && inside(el)) hits.push({ consumer, el })
  }
  return hits
}

function consumerOf(target: Node): RegisteredConsumer | undefined {
  return pickBySpecificity(hitsWhere((el) => el.contains(target)))
}

function resolveConsumer(position: TauriDropPosition): RegisteredConsumer | undefined {
  if (typeof document.elementFromPoint === 'function') {
    const elAtPoint = document.elementFromPoint(position.x, position.y)
    return elAtPoint ? consumerOf(elAtPoint) : undefined
  }
  return pickBySpecificity(hitsWhere((el) => pointInRect(position, el.getBoundingClientRect())))
}

let hovered: HTMLElement | null = null
const hoverListeners = new Set<() => void>()

function setHovered(el: HTMLElement | null): void {
  if (el === hovered) return
  hovered = el
  for (const listener of hoverListeners) listener()
}

function subscribeHover(listener: () => void): () => void {
  hoverListeners.add(listener)
  return () => hoverListeners.delete(listener)
}

function carriesFiles(event: DragEvent): boolean {
  return Array.from(event.dataTransfer?.types ?? []).includes('Files')
}

function trackDragOver(event: DragEvent): void {
  if (!carriesFiles(event) || !(event.target instanceof Node)) return
  setHovered(consumerOf(event.target)?.containerRef.current ?? null)
}

function trackDragLeave(event: DragEvent): void {
  if (!event.relatedTarget) setHovered(null)
}

function endDrag(): void {
  setHovered(null)
}

let dragWatch: AbortController | undefined

function watchDrags(): void {
  dragWatch = new AbortController()
  const options = { capture: true, signal: dragWatch.signal }
  document.addEventListener('dragover', trackDragOver, options)
  document.addEventListener('dragleave', trackDragLeave, options)
  document.addEventListener('dragend', endDrag, options)
  document.addEventListener('drop', endDrag, options)
}

function dispatchDrop(position: TauriDropPosition, paths: string[]): boolean {
  const consumer = pickBySpecificity(hitsWhere((el) => el === hovered)) ?? resolveConsumer(position)
  setHovered(null)
  consumer?.onDrop(paths)
  return consumer !== undefined
}

let sharedUnlisten: (() => void) | undefined
let sharedSubscribePromise: Promise<void> | undefined
let generation = 0

function ensureSharedSubscription(): void {
  if (sharedSubscribePromise) return
  const myGeneration = ++generation
  sharedSubscribePromise = (async () => {
    const { getCurrentWebview } = await import('@tauri-apps/api/webview')
    const stop = await getCurrentWebview().onDragDropEvent((event) => {
      if (event.payload.type !== 'drop') return
      dispatchDrop(event.payload.position, event.payload.paths)
    })
    if (myGeneration !== generation) {
      stop()
      return
    }
    sharedUnlisten = stop
  })()
}

export function deliverShellFileDrop(position: TauriDropPosition, paths: string[]): boolean {
  return dispatchDrop(position, paths)
}

function releaseSharedSubscriptionIfIdle(): void {
  if (consumers.size > 0) return
  dragWatch?.abort()
  setHovered(null)
  generation += 1
  sharedSubscribePromise = undefined
  if (sharedUnlisten) {
    sharedUnlisten()
    sharedUnlisten = undefined
  }
}

export function useTauriFileDrop(
  containerRef: RefObject<HTMLElement | null>,
  onDrop: (paths: string[]) => void,
): boolean {
  const latest = useRef({ containerRef, onDrop })
  useEffect(() => {
    latest.current = { containerRef, onDrop }
  })

  useEffect(() => {
    const self: RegisteredConsumer = {
      containerRef: {
        get current() {
          return latest.current.containerRef.current
        },
      },
      onDrop: (paths) => latest.current.onDrop(paths),
    }
    if (consumers.size === 0) watchDrags()
    consumers.add(self)
    if (isTauri()) ensureSharedSubscription()

    return () => {
      consumers.delete(self)
      releaseSharedSubscriptionIfIdle()
    }
  }, [])

  return useSyncExternalStore(
    subscribeHover,
    () => hovered !== null && hovered === containerRef.current,
  )
}
