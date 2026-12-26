import { useCallback } from 'react'
import type { PaneClient } from '@/sdk/pane/pane-client'

const BARE = 'names'

type Mover = Pick<PaneClient, 'moveWindow'>

function listenForDrag(node: HTMLElement, controls: Mover) {
  const drag = (event: MouseEvent) => {
    const target = event.target
    const bare = target === node || (target instanceof Element && target.classList.contains(BARE))
    if (event.button === 0 && bare) controls.moveWindow()
  }
  node.addEventListener('mousedown', drag)
  return () => node.removeEventListener('mousedown', drag)
}

export function useWindowDrag(controls: Mover | undefined) {
  return useCallback(
    (node: HTMLElement | null) => (node && controls ? listenForDrag(node, controls) : undefined),
    [controls],
  )
}
