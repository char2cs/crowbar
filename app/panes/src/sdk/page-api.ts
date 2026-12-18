import { PaneClient } from './pane/pane-client'
import type { PaneParams } from './pane/pane-params'
import { shellChannel } from './shell/shell-channel'

const shared: { client: PaneClient | null } = { client: null }

export function page(): PaneClient {
  if (shared.client) return shared.client
  const channel = shellChannel()
  if (!channel) throw new Error('crowbar: this page is not hosted by the shell')
  shared.client = new PaneClient(channel, '')
  return shared.client
}

export function request(method: string, params?: unknown): Promise<unknown> {
  return page().request(method, params)
}

export function open(tabId: string, params: PaneParams): void {
  page().open(tabId, params)
}
