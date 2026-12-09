import type { KeyboardEvent } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { onFindShortcut } from '@/review/components/find-shortcut'

function keyEvent(init: Partial<KeyboardEvent>) {
  return {
    key: 'f',
    metaKey: false,
    ctrlKey: false,
    preventDefault: vi.fn(),
    ...init,
  } as KeyboardEvent
}

describe('onFindShortcut', () => {
  it.each([
    { init: { metaKey: true }, opens: true },
    { init: { ctrlKey: true, key: 'F' }, opens: true },
    { init: {}, opens: false },
    { init: { ctrlKey: true, key: 'g' }, opens: false },
  ])('with $init search opens: $opens', ({ init, opens }) => {
    const open = vi.fn()
    const event = keyEvent(init)

    onFindShortcut(event, open)

    expect(open).toHaveBeenCalledTimes(opens ? 1 : 0)
    expect(vi.mocked(event.preventDefault)).toHaveBeenCalledTimes(opens ? 1 : 0)
  })
})
