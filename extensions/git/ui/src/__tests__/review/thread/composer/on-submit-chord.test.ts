import type { KeyboardEvent } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { onSubmitChord } from '@/review/thread/composer/on-submit-chord'

function keyEvent(init: Partial<KeyboardEvent>) {
  return {
    key: 'Enter',
    metaKey: false,
    ctrlKey: false,
    preventDefault: vi.fn(),
    ...init,
  } as KeyboardEvent
}

describe('onSubmitChord', () => {
  it.each([
    { init: { metaKey: true }, runs: true },
    { init: { ctrlKey: true }, runs: true },
    { init: {}, runs: false },
    { init: { metaKey: true, key: 'a' }, runs: false },
  ])('with $init the action runs: $runs', ({ init, runs }) => {
    const action = vi.fn()
    const event = keyEvent(init)

    onSubmitChord(event, action)

    expect(action).toHaveBeenCalledTimes(runs ? 1 : 0)
    expect(vi.mocked(event.preventDefault)).toHaveBeenCalledTimes(runs ? 1 : 0)
  })
})
