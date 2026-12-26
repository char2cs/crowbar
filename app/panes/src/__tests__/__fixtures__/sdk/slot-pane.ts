import { act } from '@testing-library/react'
import { PaneClient } from '@/sdk/pane/pane-client'
import type { PaneChannel } from '@/sdk/pane/pane-channel'

export const TYPE = {
  extensionId: 'draw',
  id: 'draw.sketch',
  title: 'Sketch',
  mime: [],
  open: 'open',
}

export function pane() {
  const posted: string[] = []
  const channel: PaneChannel = { post: (text) => posted.push(text), onmessage: null }
  const client = new PaneClient(channel, 'chat')
  const deliver = (frame: object) =>
    act(() => channel.onmessage?.(JSON.stringify({ sdk: 1, ...frame })))
  return { client, deliver, posted }
}
