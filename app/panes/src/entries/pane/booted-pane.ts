import type { PaneClient } from '@/sdk/pane/pane-client'

export interface BootedPane {
  client: PaneClient
  container: HTMLElement
}
