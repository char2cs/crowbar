import { useEffect, useRef, type RefObject } from 'react'
import type { Terminal } from '@xterm/xterm'
import type { FitAddon } from '@xterm/addon-fit'
import type { TerminalConnection } from '@/lib/terminal/terminal-connection'
import { pollUntilResizeSettles, watchDevicePixelRatio } from '../../lib/xterm/refit'

interface UsePtySizeSyncOptions {
  terminal: Terminal | null
  fitAddon: FitAddon | null
  container: HTMLElement | null
  connection: TerminalConnection | null
  isVisible: boolean
}

interface SyncedSize {
  connection: TerminalConnection
  rows: number
  cols: number
}

const isResizingPanes = () => document.documentElement.hasAttribute('data-pane-resizing')

export function fitToContainer(fitAddon: FitAddon | null, container: HTMLElement | null): void {
  if (!fitAddon || !container) return
  const rect = container.getBoundingClientRect()
  if (rect.width <= 0 || rect.height <= 0) return
  fitAddon.fit()
}

function sameSize(last: SyncedSize | null, connection: TerminalConnection, terminal: Terminal) {
  if (!last || last.connection !== connection) return false
  return last.rows === terminal.rows && last.cols === terminal.cols
}

function makeSync(options: UsePtySizeSyncOptions, lastSynced: { current: SyncedSize | null }) {
  const { terminal, connection, isVisible } = options
  return () => {
    const ready = terminal && connection?.alive && isVisible
    if (!ready) return
    if (sameSize(lastSynced.current, connection, terminal)) return
    const { rows, cols } = terminal
    connection.resize(rows, cols)
    lastSynced.current = { connection, rows, cols }
  }
}

class RefitScheduler {
  private frame: number | null = null
  private cancelSettle: (() => void) | null = null

  constructor(private readonly refit: () => void) {}

  readonly schedule = (): void => {
    if (isResizingPanes()) return this.waitForSettle()
    if (this.frame !== null) return
    this.frame = requestAnimationFrame(() => {
      this.frame = null
      this.refit()
    })
  }

  cancel(): void {
    if (this.frame !== null) cancelAnimationFrame(this.frame)
    this.cancelSettle?.()
  }

  private waitForSettle(): void {
    this.cancelSettle ??= pollUntilResizeSettles({
      isResizing: isResizingPanes,
      onSettled: () => this.settled(),
      requestFrame: (cb) => requestAnimationFrame(cb),
      cancelFrame: (id) => cancelAnimationFrame(id),
    })
  }

  private settled(): void {
    this.cancelSettle = null
    this.refit()
  }
}

function refitFor(
  fitAddon: FitAddon,
  container: HTMLElement,
  syncRef: RefObject<() => void>,
): () => void {
  return () => {
    fitToContainer(fitAddon, container)
    syncRef.current()
  }
}

function observeContainerResize(container: HTMLElement, refit: () => void): () => void {
  const scheduler = new RefitScheduler(refit)
  const observer = new ResizeObserver(scheduler.schedule)
  observer.observe(container)
  const stopWatchingDpr = watchDevicePixelRatio(scheduler.schedule)
  return () => {
    observer.disconnect()
    stopWatchingDpr()
    scheduler.cancel()
  }
}

export function usePtySizeSync(options: UsePtySizeSyncOptions): void {
  const { terminal, fitAddon, container, connection, isVisible } = options
  const lastSyncedRef = useRef<SyncedSize>(null)
  const syncRef = useRef<() => void>(() => {})

  useEffect(() => {
    syncRef.current = makeSync(
      { terminal, fitAddon, container, connection, isVisible },
      lastSyncedRef,
    )
    fitToContainer(fitAddon, container)
    syncRef.current()
  }, [terminal, fitAddon, container, connection, isVisible])

  useEffect(() => {
    if (!terminal) return
    const disposable = terminal.onResize(() => syncRef.current())
    return () => disposable.dispose()
  }, [terminal])

  useEffect(() => {
    const observable = terminal && fitAddon && container && typeof ResizeObserver !== 'undefined'
    if (!observable) return
    return observeContainerResize(container, refitFor(fitAddon, container, syncRef))
  }, [terminal, fitAddon, container])
}
