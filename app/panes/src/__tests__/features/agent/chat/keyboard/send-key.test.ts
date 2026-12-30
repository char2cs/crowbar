import type { KeyboardEvent } from 'react'
import { setPointer } from '@/__tests__/__fixtures__/shell/set-pointer'
import { afterEach, describe, expect, it } from 'vitest'

const { isSendKey } = await import('@/features/agent/chat/keyboard/send-key')

const press = (init: object) =>
  ({
    key: 'Enter',
    shiftKey: false,
    nativeEvent: { isComposing: false },
    ...init,
  }) as unknown as KeyboardEvent

afterEach(() => {
  setPointer('fine')
})

describe('isSendKey', () => {
  it.each([
    { name: 'sends on a plain Enter', init: {}, pointer: 'fine' as const, sends: true },
    {
      name: 'does not send on another key',
      init: { key: 'a' },
      pointer: 'fine' as const,
      sends: false,
    },
    {
      name: 'leaves Shift+Enter as a new line',
      init: { shiftKey: true },
      pointer: 'fine' as const,
      sends: false,
    },
    {
      name: 'leaves the Enter that ends a composition to the input method',
      init: { nativeEvent: { isComposing: true } },
      pointer: 'fine' as const,
      sends: false,
    },
    {
      name: 'leaves Enter as a new line for fingers',
      init: {},
      pointer: 'coarse' as const,
      sends: false,
    },
  ])('$name', ({ init, pointer, sends }) => {
    setPointer(pointer)
    expect(isSendKey(press(init))).toBe(sends)
  })
})
