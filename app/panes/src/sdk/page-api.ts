import { PaneClient } from './pane/pane-client.js'
import type { PaneParams } from './pane/pane-params.js'
import { shellChannel } from './shell/shell-channel.js'

const shared: { client: PaneClient | null } = { client: null }

export function page(): PaneClient {
  if (shared.client) return shared.client
  const channel = shellChannel()
  if (!channel) throw new Error('crowbar: this page is not hosted by the shell')
  const typeId = new URLSearchParams(window.location.search).get('t') ?? ''
  shared.client = new PaneClient(channel, typeId)
  return shared.client
}

export function request(method: string, params?: unknown): Promise<unknown> {
  return page().request(method, params)
}

export function open(tabId: string, params: PaneParams): void {
  const client = page()
  const [, extensionId] = client.typeId.split('.')
  client.open(`ext.${extensionId}.${tabId}`, params)
}
