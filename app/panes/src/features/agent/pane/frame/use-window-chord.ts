import { useEffect, useEffectEvent } from 'react'
import { eventMatchesChord } from '@/features/keymaps/lib/chord'
import { getActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'

function chordTargetsWorkspace(event: KeyboardEvent, chord: string, wsId: string): boolean {
  if (event.defaultPrevented || !eventMatchesChord(event, chord)) return false
  return getActiveWorkspaceId() === wsId
}

function listenForChord(chord: string, wsId: string, fire: () => void): () => void {
  const onKeyDown = (event: KeyboardEvent) => {
    if (!chordTargetsWorkspace(event, chord, wsId)) return
    event.preventDefault()
    fire()
  }
  window.addEventListener('keydown', onKeyDown)
  return () => window.removeEventListener('keydown', onKeyDown)
}

export function useWindowChord({
  chord,
  enabled,
  wsId,
  onChord,
}: {
  chord: string | undefined
  enabled: boolean
  wsId: string
  onChord: () => void
}) {
  const fire = useEffectEvent(onChord)
  useEffect(() => {
    if (!enabled || !chord) return
    return listenForChord(chord, wsId, fire)
  }, [enabled, chord, wsId])
}
