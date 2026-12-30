import type { PaneClient } from '@/sdk/pane/pane-client'

const KEYBOARD_ATTRIBUTE = 'data-keyboard'

export function followVisibleHeight(client: Pick<PaneClient, 'onVisibleHeight'>): () => void {
  const root = document.documentElement
  return client.onVisibleHeight(({ height, duration, keyboard }) => {
    root.style.setProperty('--visible-duration', `${duration}s`)
    root.style.setProperty('--visible-height', `${height}px`)
    root.toggleAttribute(KEYBOARD_ATTRIBUTE, keyboard)
  })
}
