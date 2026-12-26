import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ExtensionAttachmentChip } from '@/features/agent/composer/slot/extension-attachment-chip'
import { followSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { pane, TYPE } from '@/__tests__/__fixtures__/sdk/slot-pane'

describe('ExtensionAttachmentChip', () => {
  it.each([
    { name: 'declared by an enabled extension', items: [TYPE], shown: 'Sketch', off: false },
    { name: 'declared by an extension that is off', items: [], shown: 'draw.sketch', off: true },
  ])('draws a chip for a type $name', ({ items, shown, off }) => {
    const { client, deliver } = pane()
    const stop = followSlotFeed(client)
    deliver({ kind: 'slot.attachment-types', items })
    render(<ExtensionAttachmentChip typeId="draw.sketch" blobKey="b1" />)
    expect(screen.getByText(shown)).toBeInTheDocument()
    expect(screen.queryByText('unavailable') !== null).toBe(off)
    stop()
  })

  it('asks the extension to open the attachment when its chip is clicked', () => {
    const { client, deliver, posted } = pane()
    const stop = followSlotFeed(client)
    deliver({ kind: 'slot.attachment-types', items: [TYPE] })
    render(<ExtensionAttachmentChip typeId="draw.sketch" blobKey="b1" />)
    const chip = screen.getByRole('button', { name: /sketch/i })
    const before = posted.length
    expect(fireEvent.mouseDown(chip)).toBe(false)
    fireEvent.click(chip)
    expect(posted.slice(before).map((frame) => JSON.parse(frame))).toEqual([
      {
        sdk: 1,
        kind: 'slot.action',
        extensionId: 'draw',
        action: 'open',
        params: { type: 'draw.sketch', blob: 'b1' },
      },
    ])
    stop()
  })

  it('stays inert for a type nothing declares', () => {
    const { client, deliver, posted } = pane()
    const stop = followSlotFeed(client)
    deliver({ kind: 'slot.attachment-types', items: [] })
    const before = posted.length
    render(<ExtensionAttachmentChip typeId="draw.sketch" blobKey="b1" />)
    fireEvent.click(screen.getByText('unavailable'))
    expect(screen.queryByRole('button')).toBeNull()
    expect(posted).toHaveLength(before)
    stop()
  })
})
