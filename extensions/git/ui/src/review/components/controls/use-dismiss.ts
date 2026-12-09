import { useEffect, type RefObject } from 'react'

const DISMISS_KEY = 'Escape'

interface DismissOptions {
  active: boolean
  onDismiss(): void
}

function listenForDismiss(root: () => HTMLElement | null, onDismiss: () => void): () => void {
  const onPointerDown = (event: PointerEvent) => {
    if (!root()?.contains(event.target as Node)) onDismiss()
  }
  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key === DISMISS_KEY) onDismiss()
  }
  document.addEventListener('pointerdown', onPointerDown)
  document.addEventListener('keydown', onKeyDown)
  return () => {
    document.removeEventListener('pointerdown', onPointerDown)
    document.removeEventListener('keydown', onKeyDown)
  }
}

export function useDismiss(rootRef: RefObject<HTMLElement | null>, options: DismissOptions): void {
  const { active, onDismiss } = options
  useEffect(
    () => (active ? listenForDismiss(() => rootRef.current, onDismiss) : undefined),
    [rootRef, active, onDismiss],
  )
}
