import { render, screen } from '@testing-library/react'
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
    render(<ExtensionAttachmentChip typeId="draw.sketch" />)
    expect(screen.getByText(shown)).toBeInTheDocument()
    expect(screen.queryByText('unavailable') !== null).toBe(off)
    stop()
  })
})
