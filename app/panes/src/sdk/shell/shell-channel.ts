import type { PaneChannel } from '../pane/pane-channel.js'

const FRAMED = Symbol()

interface ChannelWindow {
  crowbar?: PaneChannel
  [FRAMED]?: PaneChannel
}

function createParentChannel(): PaneChannel {
  const channel: PaneChannel = {
    post: (text) => window.parent.postMessage(text, '*'),
    onmessage: null,
  }
  window.addEventListener('message', (event) => {
    if (event.source !== window.parent || typeof event.data !== 'string') return
    channel.onmessage?.(event.data)
  })
  return channel
}

export function shellChannel(): PaneChannel | null {
  const host = window as unknown as ChannelWindow
  if (host.crowbar && typeof host.crowbar.post === 'function') return host.crowbar
  if (window.parent === window) return null
  host[FRAMED] ??= createParentChannel()
  return host[FRAMED]
}
