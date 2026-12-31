import type { PaneChannel } from '@/sdk/pane/pane-channel'

const RELAY = { url: 'ws://127.0.0.1:4100', token: 'abc' }

const page = window as unknown as Record<string, unknown>

export function enterShell(host = 'local'): PaneChannel {
  const channel: PaneChannel = { post: () => {}, onmessage: null }
  page.crowbar = channel
  page.__CROWBAR__ = { api: `crowbar://${host}`, host, ws: RELAY }
  return channel
}

export function leaveShell(): void {
  delete page.crowbar
  delete page.__CROWBAR__
}
