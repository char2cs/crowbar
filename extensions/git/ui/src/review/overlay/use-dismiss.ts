import { useEffect, type RefObject } from 'react'

const DISMISS_KEY = 'Escape'

interface DismissOptions {
  active: boolean
  onDismiss(): void
  floatingRef?: RefObject<HTMLElement | null>
}

function listenForDismiss(isInside: (target: Node) => boolean, onDismiss: () => void): () => void {
  const onPointerDown = (event: PointerEvent) => {
    if (!isInside(event.target as Node)) onDismiss()
  }
  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key === DISMISS_KEY) onDismiss()
  }
  document.addEventListener('pointerdown', onPointerDown)
  document.addEventListener('keydown', onKeyDown)
  document.addEventListener('scroll', onDismiss, true)
  return () => {
    document.removeEventListener('pointerdown', onPointerDown)
    document.removeEventListener('keydown', onKeyDown)
    document.removeEventListener('scroll', onDismiss, true)
  }
}

export function useDismiss(rootRef: RefObject<HTMLElement | null>, options: DismissOptions): void {
  const { active, onDismiss, floatingRef } = options
  useEffect(() => {
    if (!active) return undefined
    const isInside = (target: Node) =>
      [rootRef, floatingRef].some((ref) => ref?.current?.contains(target))
    return listenForDismiss(isInside, onDismiss)
  }, [rootRef, floatingRef, active, onDismiss])
}
