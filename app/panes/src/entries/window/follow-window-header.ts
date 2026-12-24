import { createStore } from 'zustand'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { WindowHeader } from '@/sdk/layout/window-header'

export const windowHeader = createStore<WindowHeader>()(() => ({
  inset: 0,
  height: 0,
  close: false,
}))

export function followWindowHeader(client: Pick<PaneClient, 'onWindowHeader'>): void {
  client.onWindowHeader((header) => windowHeader.setState(header, true))
}
