import { useEffect } from 'react'
import { useEffectiveChordMap } from '@/features/keymaps/hooks/use-effective-keymap'
import { eventMatchesChord } from '@/features/keymaps/lib/chord'
import { AGENT_ZOOM_IN, AGENT_ZOOM_OUT, AGENT_ZOOM_RESET } from '@/features/keymaps/registry'
import { useZoomStore } from '@/features/window/stores/layout/zoom-store'

function zoomAction(chordMap: Record<string, string>, e: KeyboardEvent): (() => void) | null {
  const matches = (commandId: string): boolean => {
    const chord = chordMap[commandId]
    return chord ? eventMatchesChord(e, chord) : false
  }
  const { zoomIn, zoomOut, resetZoom } = useZoomStore.getState().actions
  if (matches(AGENT_ZOOM_IN)) return zoomIn
  if (matches(AGENT_ZOOM_OUT)) return zoomOut
  if (matches(AGENT_ZOOM_RESET)) return resetZoom
  return null
}

function listenForZoom(chordMap: Record<string, string>): () => void {
  const handleKeyDown = (e: KeyboardEvent) => {
    if (e.defaultPrevented || e.repeat) return
    const action = zoomAction(chordMap, e)
    if (!action) return
    e.preventDefault()
    action()
  }
  window.addEventListener('keydown', handleKeyDown)
  return () => window.removeEventListener('keydown', handleKeyDown)
}

export function useZoomKeyboard(): void {
  const chordMap = useEffectiveChordMap()
  useEffect(() => listenForZoom(chordMap), [chordMap])
}
