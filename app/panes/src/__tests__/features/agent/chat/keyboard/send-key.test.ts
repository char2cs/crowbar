import type { KeyboardEvent } from 'react'
import { setPointer } from '@/__tests__/__fixtures__/shell/set-pointer'
import { afterEach, describe, expect, it } from 'vitest'
import { useDeviceTraits } from '@/lib/shell/device-traits'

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
  useDeviceTraits.setState({ traits: [] })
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

  it('sends with the Return of a keyboard that is plugged into a phone', () => {
    setPointer('coarse')
    useDeviceTraits.setState({ traits: ['hardwareKeyboard'] })
    expect(isSendKey(press({}))).toBe(true)
    expect(isSendKey(press({ shiftKey: true }))).toBe(false)
  })
})
