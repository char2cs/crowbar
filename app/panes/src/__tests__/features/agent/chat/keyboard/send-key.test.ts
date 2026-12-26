import type { KeyboardEvent } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

const { isSendKey } = await import('@/features/agent/chat/keyboard/send-key')

const press = (init: object) =>
  ({
    key: 'Enter',
    shiftKey: false,
    nativeEvent: { isComposing: false },
    ...init,
  }) as unknown as KeyboardEvent

afterEach(() => {
  platform.mobile = false
})

describe('isSendKey', () => {
  it.each([
    { name: 'sends on a plain Enter', init: {}, mobile: false, sends: true },
    { name: 'does not send on another key', init: { key: 'a' }, mobile: false, sends: false },
    {
      name: 'leaves Shift+Enter as a new line',
      init: { shiftKey: true },
      mobile: false,
      sends: false,
    },
    {
      name: 'leaves the Enter that ends a composition to the input method',
      init: { nativeEvent: { isComposing: true } },
      mobile: false,
      sends: false,
    },
    { name: 'leaves Enter as a new line on the phone', init: {}, mobile: true, sends: false },
  ])('$name', ({ init, mobile, sends }) => {
    platform.mobile = mobile
    expect(isSendKey(press(init))).toBe(sends)
  })
})
