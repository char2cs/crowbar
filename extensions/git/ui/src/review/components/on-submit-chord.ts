import type { KeyboardEvent } from 'react'

export function onSubmitChord(event: KeyboardEvent, action: () => void): void {
  const chord = event.metaKey || event.ctrlKey
  if (!chord || event.key !== 'Enter') return
  event.preventDefault()
  action()
}
