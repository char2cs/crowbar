import { describe, expect, it, vi } from 'vitest'
import { messageMenuItems } from '@/review/thread/message/message-menu-items'

type Permissions = Pick<Parameters<typeof messageMenuItems>[0], 'canEdit' | 'canDelete'>

function labels({ canEdit, canDelete }: Permissions): string[] {
  const noop = vi.fn()
  return messageMenuItems({
    canEdit,
    canDelete,
    onEdit: noop,
    onCopy: noop,
    onDelete: noop,
  }).map((item) => item.label)
}

describe('messageMenuItems', () => {
  it.each([
    { canEdit: false, canDelete: false, expected: ['Copy as Markdown'] },
    { canEdit: true, canDelete: false, expected: ['Edit', 'Copy as Markdown'] },
    { canEdit: false, canDelete: true, expected: ['Copy as Markdown', 'Delete'] },
    { canEdit: true, canDelete: true, expected: ['Edit', 'Copy as Markdown', 'Delete'] },
  ])(
    'offers $expected when edit=$canEdit delete=$canDelete',
    ({ canEdit, canDelete, expected }) => {
      expect(labels({ canEdit, canDelete })).toEqual(expected)
    },
  )

  it('wires each item to its handler and marks delete as destructive', () => {
    const onEdit = vi.fn()
    const onCopy = vi.fn()
    const onDelete = vi.fn()

    const items = messageMenuItems({ canEdit: true, canDelete: true, onEdit, onCopy, onDelete })
    items.forEach((item) => item.onSelect())

    expect([onEdit, onCopy, onDelete].map((handler) => handler.mock.calls.length)).toEqual([
      1, 1, 1,
    ])
    expect(items.map((item) => 'destructive' in item)).toEqual([false, false, true])
  })
})
