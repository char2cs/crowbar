import type { KeyboardEvent } from 'react'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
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
  setDevice('computer')
  useDeviceTraits.setState({ traits: [] })
})

describe('isSendKey', () => {
  it.each([
    { name: 'sends on a plain Enter', init: {}, device: 'computer' as const, sends: true },
    {
      name: 'does not send on another key',
      init: { key: 'a' },
      device: 'computer' as const,
      sends: false,
    },
    {
      name: 'leaves Shift+Enter as a new line',
      init: { shiftKey: true },
      device: 'computer' as const,
      sends: false,
    },
    {
      name: 'leaves the Enter that ends a composition to the input method',
      init: { nativeEvent: { isComposing: true } },
      device: 'computer' as const,
      sends: false,
    },
    {
      name: 'sends on a plain Enter of a computer with a touch screen',
      init: {},
      device: 'touchComputer' as const,
      sends: true,
    },
    {
      name: 'leaves Enter as a new line on a phone',
      init: {},
      device: 'phone' as const,
      sends: false,
    },
  ])('$name', ({ init, device, sends }) => {
    setDevice(device)
    expect(isSendKey(press(init))).toBe(sends)
  })

  it('sends with the Return of a keyboard that is plugged into a phone', () => {
    setDevice('phone')
    useDeviceTraits.setState({ traits: ['hardwareKeyboard'] })
    expect(isSendKey(press({}))).toBe(true)
    expect(isSendKey(press({ shiftKey: true }))).toBe(false)
  })
})
