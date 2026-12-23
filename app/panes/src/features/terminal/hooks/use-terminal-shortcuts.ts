import { useEffect, useEffectEvent } from 'react'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { TerminalSearchState } from './search/terminal-search-state'

const DEFAULT_FONT_SIZE = 14
const MIN_FONT_SIZE = 8
const MAX_FONT_SIZE = 32
const ZOOM_STEP = 2

type SearchControls = Pick<TerminalSearchState, 'isVisible' | 'open' | 'close'>

function setFontSize(size: number): void {
  useSettingsStore.getState().updateSetting('terminalFontSize', size)
}

function zoomBy(delta: number): void {
  const current = useSettingsStore.getState().settings.terminalFontSize
  setFontSize(Math.min(Math.max(current + delta, MIN_FONT_SIZE), MAX_FONT_SIZE))
}

function zoomDelta(key: string): number | null {
  if (key === '+' || key === '=') return ZOOM_STEP
  if (key === '-') return -ZOOM_STEP
  return null
}

function hasModifier(event: KeyboardEvent): boolean {
  return event.ctrlKey || event.metaKey
}

function applyZoomKey(event: KeyboardEvent): void {
  if (event.key === '0') {
    event.preventDefault()
    setFontSize(DEFAULT_FONT_SIZE)
    return
  }
  const delta = zoomDelta(event.key)
  if (delta === null) return
  event.preventDefault()
  zoomBy(delta)
}

function handleTerminalKey(
  event: KeyboardEvent,
  container: HTMLElement | null,
  search: SearchControls,
): void {
  const focused =
    container?.contains(event.target as Node) || container?.contains(document.activeElement)
  const findable = focused || search.isVisible
  const findChord = hasModifier(event) && event.key.toLowerCase() === 'f'
  if (findChord && findable) {
    event.preventDefault()
    event.stopPropagation()
    search.open()
  }
  if (event.key === 'Escape' && search.isVisible) {
    event.preventDefault()
    search.close()
  }
  if (focused && hasModifier(event)) applyZoomKey(event)
}

interface TerminalShortcutsOptions {
  isActive: boolean
  container: HTMLElement | null
  search: SearchControls
}

export function useTerminalShortcuts({
  isActive,
  container,
  search,
}: TerminalShortcutsOptions): void {
  const onWindowKeyDown = useEffectEvent((event: KeyboardEvent) =>
    handleTerminalKey(event, container, search),
  )

  useEffect(() => {
    if (!isActive) return
    const handleKeyDown = (event: KeyboardEvent) => onWindowKeyDown(event)
    window.addEventListener('keydown', handleKeyDown, true)
    return () => window.removeEventListener('keydown', handleKeyDown, true)
  }, [isActive])
}
