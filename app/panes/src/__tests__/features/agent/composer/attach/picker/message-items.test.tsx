import { describe, expect, it, vi } from 'vitest'
import { messageItems } from '@/features/agent/composer/attach/picker/message-items'
import type { PlusItem } from '@/features/agent/composer/attach/picker/plus-item'

const declared = (id: string): PlusItem => ({
  id,
  label: id,
  icon: <i />,
  glyph: 'PuzzlePiece',
  run: vi.fn(),
})

describe('messageItems', () => {
  it.each([
    { name: 'plain', stash: undefined, extra: [], ids: ['mention', 'command', 'thread'] },
    {
      name: 'with a stash',
      stash: vi.fn(),
      extra: [],
      ids: ['mention', 'command', 'thread', 'restore-stash'],
    },
    {
      name: 'with declared actions',
      stash: undefined,
      extra: [declared('one'), declared('two')],
      ids: ['mention', 'command', 'thread', 'one', 'two'],
    },
  ])('lists what a message takes, $name', ({ stash, extra, ids }) => {
    const actions = {
      onMentionFile: vi.fn(),
      onMentionThread: vi.fn(),
      onStartCommand: vi.fn(),
      onRestoreStash: stash,
    }
    const items = messageItems(actions, extra)

    expect(items.map(({ id }) => id)).toEqual(ids)
    items.forEach(({ run }) => run())
    expect(actions.onMentionFile).toHaveBeenCalledOnce()
    expect(actions.onMentionThread).toHaveBeenCalledOnce()
    expect(actions.onStartCommand).toHaveBeenCalledOnce()
  })

  it('divides the declared actions from the rest only once', () => {
    const actions = { onMentionFile: vi.fn(), onMentionThread: vi.fn(), onStartCommand: vi.fn() }
    const items = messageItems(actions, [declared('one'), declared('two')])
    expect(items.slice(-2).map(({ divider }) => divider)).toEqual([true, false])
  })
})
