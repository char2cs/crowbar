import type { KeyboardEvent } from 'react'

export function onFindShortcut(event: KeyboardEvent, open: () => void): void {
  const chord = event.metaKey || event.ctrlKey
  if (!chord || event.key.toLowerCase() !== 'f') return
  event.preventDefault()
  open()
}
