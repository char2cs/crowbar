import type { ITerminalOptions, Terminal } from '@xterm/xterm'
import { useEffect, useMemo, useRef, useState, type RefObject } from 'react'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { Settings } from '@/features/settings/types/settings'
import { useZoomStore } from '@/features/window/stores/viewport/zoom-store'
import type { TerminalAddons } from './addon/terminal-addons'
import type { XtermInstance } from './xterm-instance'
import { useTerminalTheme } from './use-terminal-theme'
import { fitToContainer } from './use-pty-size-sync'
import { mountXterm } from '../lib/xterm/mount-xterm'
import type { MountedXterm } from '../lib/xterm/mounted-xterm'
import { terminalLinksFor } from '../lib/link/terminal-links'
import type { TerminalView } from '../lib/terminal-view'
import type { ControlKey } from '../lib/input/control-key'
import { useControlKeyStore } from '../stores/control-key-store'
import { resolveTerminalFont } from '../lib/xterm/resolve-font'
import { roundToTenth } from '@/lib/styling/round-to-tenth'

interface UseXtermInstanceOptions {
  sessionId: string
  workspaceId: string
  paneId?: string
  container: HTMLDivElement | null
  enabled: boolean
  write: (data: string, origin: string) => void
}

interface LiveOptions {
  fontFamily: string
  lineHeight: number
  scrollback: number
  cursorStyle: Settings['terminalCursorStyle']
  cursorBlink: boolean
  fontSize: number
  letterSpacing: number
  cursorWidth: number
}

interface MountOptions extends LiveOptions {
  getTerminalTheme: () => ITerminalOptions['theme']
}

interface Latest {
  write: (data: string, origin: string) => void
  sessionId: string
  view: TerminalView
}

const emptyInstance = (): XtermInstance => ({ terminal: null, addons: null })

function useLatest({ write, sessionId, workspaceId, paneId }: UseXtermInstanceOptions) {
  const latest = useRef<Latest>({ write, sessionId, view: { workspaceId, paneId } })
  useEffect(() => {
    latest.current = { write, sessionId, view: { workspaceId, paneId } }
  }, [write, sessionId, workspaceId, paneId])
  return latest
}

function useLiveOptions(): LiveOptions {
  const fontFamily = useSettingsStore((state) => state.settings.terminalFontFamily)
  const baseFontSize = useSettingsStore((state) => state.settings.terminalFontSize)
  const lineHeight = useSettingsStore((state) => state.settings.terminalLineHeight)
  const baseLetterSpacing = useSettingsStore((state) => state.settings.terminalLetterSpacing)
  const scrollback = useSettingsStore((state) => state.settings.terminalScrollback)
  const cursorStyle = useSettingsStore((state) => state.settings.terminalCursorStyle)
  const cursorBlink = useSettingsStore((state) => state.settings.terminalCursorBlink)
  const baseCursorWidth = useSettingsStore((state) => state.settings.terminalCursorWidth)
  const zoomLevel = useZoomStore.use.terminalZoomLevel()
  const fontSize = roundToTenth(baseFontSize * zoomLevel)
  const letterSpacing = baseLetterSpacing * zoomLevel
  const cursorWidth = Math.max(1, Math.round(baseCursorWidth * zoomLevel))
  return useMemo(
    () => ({
      fontFamily,
      lineHeight,
      scrollback,
      cursorStyle,
      cursorBlink,
      fontSize,
      letterSpacing,
      cursorWidth,
    }),
    [
      fontFamily,
      lineHeight,
      scrollback,
      cursorStyle,
      cursorBlink,
      fontSize,
      letterSpacing,
      cursorWidth,
    ],
  )
}

function observeBox(container: HTMLElement, onBox: () => void): () => void {
  const measure = () => {
    const rect = container.getBoundingClientRect()
    if (rect.width > 0 && rect.height > 0) onBox()
  }
  measure()
  if (typeof ResizeObserver === 'undefined') return () => {}
  const observer = new ResizeObserver(measure)
  observer.observe(container)
  return () => observer.disconnect()
}

interface BoxOptions {
  enabled: boolean
  container: HTMLDivElement | null
}

function useHasBox({ enabled, container }: BoxOptions): boolean {
  const [hasBox, setHasBox] = useState(false)
  useEffect(() => {
    const idle = !enabled || hasBox
    if (!container || idle) return
    return observeBox(container, () => setHasBox(true))
  }, [enabled, container, hasBox])
  return hasBox
}

function terminalOptions(fontFamily: string, o: MountOptions): ITerminalOptions {
  return {
    fontFamily,
    fontSize: o.fontSize,
    lineHeight: o.lineHeight,
    letterSpacing: o.letterSpacing,
    cursorBlink: o.cursorBlink,
    cursorStyle: o.cursorStyle,
    cursorWidth: o.cursorWidth,
    allowTransparency: true,
    theme: o.getTerminalTheme(),
    scrollback: o.scrollback,
    convertEol: false,
    macOptionIsMeta: true,
    rightClickSelectsWord: false,
  }
}

function controlKeyFor(latest: RefObject<Latest>): ControlKey {
  return {
    isHeld: () => useControlKeyStore.getState().heldFor === latest.current.sessionId,
    release: () => useControlKeyStore.getState().release(latest.current.sessionId),
  }
}

function mountInto(
  container: HTMLDivElement,
  fontFamily: string,
  o: MountOptions,
  latest: RefObject<Latest>,
): MountedXterm {
  return mountXterm(container, terminalOptions(fontFamily, o), {
    write: (data, origin) => latest.current.write(data, origin),
    control: controlKeyFor(latest),
    links: terminalLinksFor(
      () => latest.current.sessionId,
      () => latest.current.view,
    ),
  })
}

function reportInitFailure(error: unknown): void {
  console.error('Failed to initialize terminal:', error)
}

function startMount(
  container: HTMLDivElement,
  o: MountOptions,
  latest: RefObject<Latest>,
  setInstance: (instance: XtermInstance) => void,
): () => void {
  let disposed = false
  let mounted: MountedXterm | null = null
  void resolveTerminalFont(o.fontFamily, o.fontSize)
    .then((fontFamily) => {
      if (disposed) return
      mounted = mountInto(container, fontFamily, o, latest)
      fitToContainer(mounted.addons.fitAddon, container)
      setInstance({ terminal: mounted.terminal, addons: mounted.addons })
    })
    .catch(reportInitFailure)
  return () => {
    disposed = true
    mounted?.dispose()
    mounted = null
    setInstance(emptyInstance())
  }
}

function applyOptions(terminal: Terminal, fontFamily: string, live: LiveOptions): void {
  terminal.options.fontFamily = fontFamily
  terminal.options.fontSize = live.fontSize
  terminal.options.lineHeight = live.lineHeight
  terminal.options.letterSpacing = live.letterSpacing
  terminal.options.scrollback = live.scrollback
  terminal.options.cursorBlink = live.cursorBlink
  terminal.options.cursorStyle = live.cursorStyle
  terminal.options.cursorWidth = live.cursorWidth
}

function syncOptions(
  terminal: Terminal,
  addons: TerminalAddons,
  container: HTMLDivElement | null,
  live: LiveOptions,
): () => void {
  let cancelled = false
  void resolveTerminalFont(live.fontFamily, live.fontSize).then((fontFamily) => {
    if (cancelled) return
    applyOptions(terminal, fontFamily, live)
    fitToContainer(addons.fitAddon, container)
  })
  return () => {
    cancelled = true
  }
}

export function useXtermInstance(options: UseXtermInstanceOptions): XtermInstance {
  const { container, enabled } = options
  const [instance, setInstance] = useState<XtermInstance>(emptyInstance)
  const latest = useLatest(options)
  const live = useLiveOptions()
  const { getTerminalTheme } = useTerminalTheme()
  const optionsRef = useRef<MountOptions>({ ...live, getTerminalTheme })
  optionsRef.current = { ...live, getTerminalTheme }
  const hasBox = useHasBox({ enabled, container })

  useEffect(() => {
    if (!hasBox || !container) return
    return startMount(container, optionsRef.current, latest, setInstance)
  }, [hasBox, container, latest])

  const { terminal, addons } = instance
  useEffect(() => {
    if (!terminal || !addons) return
    return syncOptions(terminal, addons, container, live)
  }, [terminal, addons, container, live])

  return instance
}
