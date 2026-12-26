import { useEffect, type RefObject } from 'react'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

const INTERACTIVE_SELECTOR = "button, input, textarea, [role='button'], [role='menu']"

function isNativeInteractiveHit(target: HTMLElement): boolean {
  const isTypingSurface =
    target.classList?.contains('inputarea') || target.classList?.contains('xterm-helper-textarea')
  return !isTypingSurface && !!target.matches?.(INTERACTIVE_SELECTOR)
}

function activatePaneOnPress(paneId: string, event: MouseEvent): void {
  if (isNativeInteractiveHit(event.target as HTMLElement)) return
  const state = windowPaneStore.getState()
  if (state.activePaneId !== paneId) state.paneActions.setActivePane(paneId)
}

export function usePaneActivation(paneId: string, containerRef: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const node = containerRef.current
    if (!node) return
    const onMouseDownCapture = (e: MouseEvent) => activatePaneOnPress(paneId, e)
    node.addEventListener('mousedown', onMouseDownCapture, true)
    return () => node.removeEventListener('mousedown', onMouseDownCapture, true)
  }, [paneId, containerRef])
}
