import { act } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { followSlotFeed, useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { PaneClient } from '@/sdk/pane/pane-client'
import type { PaneChannel } from '@/sdk/pane/pane-channel'

function pane() {
  const posted: string[] = []
  const channel: PaneChannel = { post: (text) => posted.push(text), onmessage: null }
  const client = new PaneClient(channel, 'chat')
  const deliver = (frame: object) =>
    act(() => channel.onmessage?.(JSON.stringify({ sdk: 1, ...frame })))
  return { client, deliver, posted }
}

const ACTION = { extensionId: 'draw', id: 'draw.new', label: 'New', enabled: true }
const TYPE = { extensionId: 'draw', id: 'draw.sketch', title: 'Sketch', mime: [], open: 'open' }

describe('followSlotFeed', () => {
  it('holds the actions, attachment types and block renderers the shell pushes', () => {
    const { client, deliver } = pane()
    const stop = followSlotFeed(client)
    deliver({ kind: 'slot.composer.actions', items: [ACTION] })
    deliver({ kind: 'slot.attachment-types', items: [TYPE] })
    deliver({
      kind: 'slot.block-renderers',
      items: [{ extensionId: 'draw', lang: 'sketch', entry: 'ui/block.html' }],
    })
    expect(useSlotFeed.getState()).toMatchObject({
      actions: [ACTION],
      attachmentTypes: [TYPE],
      blockRenderers: [{ lang: 'sketch' }],
    })
    stop()
  })

  it('sends a slot action for the clicked item and empties when stopped', () => {
    const { client, posted } = pane()
    const stop = followSlotFeed(client)
    useSlotFeed.getState().run({ ...ACTION, params: { mode: 'blank' } })
    expect(JSON.parse(posted.at(-1)!)).toMatchObject({
      kind: 'slot.action',
      extensionId: 'draw',
      action: 'draw.new',
      params: { mode: 'blank' },
    })
    stop()
    expect(useSlotFeed.getState()).toMatchObject({ actions: [], attachmentTypes: [] })
  })
})
