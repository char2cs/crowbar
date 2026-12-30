import { describe, expect, it, vi } from 'vitest'
import type { ShellFrame } from '@/sdk/shell/shell-frame'
import { SlotFeeds } from '@/sdk/slot/feed/slot-feeds'

const items = [{ extensionId: 'git' }]
const settled = { waiting: [], didNotAnswer: [] }
const waiting = { waiting: ['git'], didNotAnswer: [] }

describe('SlotFeeds', () => {
  it.each([
    ['slot.thread-header.chips', 'chips', { items }, items, []],
    ['slot.thread.notices', 'notices', { items }, items, []],
    ['slot.new-thread.footer', 'footers', { items }, items, []],
    ['slot.new-thread.footer.state', 'footerStates', waiting, waiting, settled],
    ['slot.composer.actions', 'composerActions', { items }, items, []],
    ['slot.attachment-types', 'attachmentTypes', { items }, items, []],
    ['slot.block-renderers', 'blockRenderers', { items }, items, []],
  ] as const)('holds what %s brings until it forgets', (kind, name, body, held, empty) => {
    const slots = new SlotFeeds()
    const heard = vi.fn()
    slots[name].subscribe(heard)
    slots.receive({ sdk: 1, kind, ...body } as unknown as ShellFrame)
    expect(slots[name].current()).toEqual(held)
    slots.forget()
    expect(slots[name].current()).toEqual(empty)
    expect(heard.mock.calls).toEqual([[held], [empty]])
  })
})
