import type { PaneChannel } from '@/sdk/pane/pane-channel'

export function fakeChannel() {
  const posted: Record<string, unknown>[] = []
  const channel: PaneChannel = {
    post: (text) => posted.push(JSON.parse(text) as Record<string, unknown>),
    onmessage: null,
  }
  const deliver = (frame: object) => channel.onmessage?.(JSON.stringify(frame))
  return { channel, posted, deliver }
}
