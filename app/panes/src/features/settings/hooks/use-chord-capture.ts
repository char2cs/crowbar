import { useEffect, useEffectEvent, useState } from 'react'
import { chordFromEvent } from '@/features/keymaps/lib/chord'

function listenForChord(onChord: (chord: string) => void, onCancel: () => void): () => void {
  const handler = (e: KeyboardEvent) => {
    e.preventDefault()
    e.stopPropagation()
    if (e.key === 'Escape') return onCancel()
    const chord = chordFromEvent(e)
    if (chord) onChord(chord)
  }
  window.addEventListener('keydown', handler, { capture: true })
  return () => window.removeEventListener('keydown', handler, { capture: true })
}

export function useChordCapture(onCapture: (chord: string) => void) {
  const [capturing, setCapturing] = useState(false)

  const onChordCaptured = useEffectEvent((chord: string) => {
    onCapture(chord)
    setCapturing(false)
  })
  useEffect(() => {
    if (!capturing) return
    return listenForChord(onChordCaptured, () => setCapturing(false))
  }, [capturing])

  return { capturing, toggleCapturing: () => setCapturing((c) => !c) }
}
