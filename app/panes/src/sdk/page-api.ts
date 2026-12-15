import { PaneClient } from './pane-client'
import type { PaneParams } from './pane-params'
import { shellChannel } from './shell-channel'

let shared: PaneClient | null = null

export function page(): PaneClient {
  if (shared) return shared
  const channel = shellChannel()
  if (!channel) throw new Error('crowbar: this page is not hosted by the shell')
  shared = new PaneClient(channel, '')
  return shared
}

export function request(method: string, params?: unknown): Promise<unknown> {
  return page().request(method, params)
}

export function open(tabId: string, params: PaneParams): void {
  page().open(tabId, params)
}
