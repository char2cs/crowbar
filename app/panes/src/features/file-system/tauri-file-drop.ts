import { useEffect, useRef, useSyncExternalStore } from 'react'
import type { RefObject } from 'react'
import { isTauri } from '@/lib/native/tauri-runtime'

interface TauriDropPosition {
  x: number
  y: number
}

interface RegisteredConsumer {
  containerRef: { readonly current: HTMLElement | null }
  onDrop: (paths: string[]) => void
}

interface Hit {
  consumer: RegisteredConsumer
  el: HTMLElement
}

interface LatestDrop {
  containerRef: RefObject<HTMLElement | null>
  onDrop: (paths: string[]) => void
}

function pointInRect(position: TauriDropPosition, rect: DOMRect): boolean {
  return (
    position.x >= rect.left &&
    position.x <= rect.right &&
    position.y >= rect.top &&
    position.y <= rect.bottom
  )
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

function carriesFiles(event: DragEvent): boolean {
  return Array.from(event.dataTransfer?.types ?? []).includes('Files')
}

class LatestContainer {
  constructor(private readonly latest: RefObject<LatestDrop>) {}

  get current(): HTMLElement | null {
    return this.latest.current.containerRef.current
  }
}

class TauriDropRegistry {
  private readonly consumers = new Set<RegisteredConsumer>()
  private readonly hoverListeners = new Set<() => void>()
  private hovered: HTMLElement | null = null
  private dragWatch: AbortController | undefined
  private sharedUnlisten: (() => void) | undefined
  private sharedSubscribePromise: Promise<void> | undefined
  private generation = 0

  register(consumer: RegisteredConsumer): () => void {
    if (this.consumers.size === 0) this.watchDrags()
    this.consumers.add(consumer)
    if (isTauri()) this.ensureSharedSubscription()

    return () => {
      this.consumers.delete(consumer)
      this.releaseSharedSubscriptionIfIdle()
    }
  }

  subscribeHover = (listener: () => void): (() => void) => {
    this.hoverListeners.add(listener)
    return () => this.hoverListeners.delete(listener)
  }

  isHovering(container: HTMLElement | null): boolean {
    return this.hovered !== null && this.hovered === container
  }

  dispatchDrop(position: TauriDropPosition, paths: string[]): boolean {
    const hovering = pickBySpecificity(this.hitsWhere((el) => el === this.hovered))
    const consumer = hovering ?? this.resolveConsumer(position)
    this.setHovered(null)
    consumer?.onDrop(paths)
    return consumer !== undefined
  }

  private hitsWhere(inside: (el: HTMLElement) => boolean): Hit[] {
    return Array.from(this.consumers, (consumer) => ({
      consumer,
      el: consumer.containerRef.current,
    })).filter((hit): hit is Hit => hit.el !== null && inside(hit.el))
  }

  private consumerOf(target: Node): RegisteredConsumer | undefined {
    return pickBySpecificity(this.hitsWhere((el) => el.contains(target)))
  }

  private resolveConsumer(position: TauriDropPosition): RegisteredConsumer | undefined {
    if (typeof document.elementFromPoint === 'function') {
      const elAtPoint = document.elementFromPoint(position.x, position.y)
      return elAtPoint ? this.consumerOf(elAtPoint) : undefined
    }
    const inRect = (el: HTMLElement) => pointInRect(position, el.getBoundingClientRect())
    return pickBySpecificity(this.hitsWhere(inRect))
  }

  private setHovered(el: HTMLElement | null): void {
    if (el === this.hovered) return
    this.hovered = el
    for (const listener of this.hoverListeners) listener()
  }

  private trackDragOver = (event: DragEvent): void => {
    if (!carriesFiles(event) || !(event.target instanceof Node)) return
    this.setHovered(this.consumerOf(event.target)?.containerRef.current ?? null)
  }

  private trackDragLeave = (event: DragEvent): void => {
    if (!event.relatedTarget) this.setHovered(null)
  }

  private endDrag = (): void => this.setHovered(null)

  private watchDrags(): void {
    this.dragWatch = new AbortController()
    const options = { capture: true, signal: this.dragWatch.signal }
    document.addEventListener('dragover', this.trackDragOver, options)
    document.addEventListener('dragleave', this.trackDragLeave, options)
    document.addEventListener('dragend', this.endDrag, options)
    document.addEventListener('drop', this.endDrag, options)
  }

  private ensureSharedSubscription(): void {
    if (this.sharedSubscribePromise) return
    const myGeneration = ++this.generation
    this.sharedSubscribePromise = this.subscribeShared(myGeneration)
  }

  private async subscribeShared(myGeneration: number): Promise<void> {
    const { getCurrentWebview } = await import('@tauri-apps/api/webview')
    const stop = await getCurrentWebview().onDragDropEvent((event) => {
      if (event.payload.type !== 'drop') return
      this.dispatchDrop(event.payload.position, event.payload.paths)
    })
    if (myGeneration !== this.generation) return stop()
    this.sharedUnlisten = stop
  }

  private releaseSharedSubscriptionIfIdle(): void {
    if (this.consumers.size > 0) return
    this.dragWatch?.abort()
    this.setHovered(null)
    this.generation += 1
    this.sharedSubscribePromise = undefined
    this.sharedUnlisten?.()
    this.sharedUnlisten = undefined
  }
}

const registry = new TauriDropRegistry()

export function deliverShellFileDrop(position: TauriDropPosition, paths: string[]): boolean {
  return registry.dispatchDrop(position, paths)
}

function createConsumer(latest: RefObject<LatestDrop>): RegisteredConsumer {
  return {
    containerRef: new LatestContainer(latest),
    onDrop: (paths) => latest.current.onDrop(paths),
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

  useEffect(() => registry.register(createConsumer(latest)), [])

  return useSyncExternalStore(registry.subscribeHover, () =>
    registry.isHovering(containerRef.current),
  )
}
