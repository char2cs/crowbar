import { createStore } from 'zustand'
import type { PaneClient } from '@/sdk/pane-client'
import type { WindowHeader } from '@/sdk/window-header'

export const windowHeader = createStore<WindowHeader>()(() => ({
  inset: 0,
  height: 0,
  close: false,
}))

export function followWindowHeader(client: Pick<PaneClient, 'onWindowHeader'>): () => void {
  return client.onWindowHeader((header) => windowHeader.setState(header, true))
}
