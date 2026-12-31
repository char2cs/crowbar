import { afterEach, describe, expect, it, vi } from 'vitest'
import { hasKeys } from '@/lib/interaction/has-keys'
import { useDeviceTraits } from '@/lib/shell/device-traits'
import * as platform from '@/lib/shell/platform'

afterEach(() => {
  vi.restoreAllMocks()
  useDeviceTraits.setState({ traits: [] })
})

describe('hasKeys', () => {
  it.each([
    ['a computer', false, [] as const, true],
    ['a phone', true, [] as const, false],
    ['a phone with a keyboard', true, ['hardwareKeyboard'] as const, true],
  ])('tells whether %s has a real keyboard', (_case, phone, traits, expected) => {
    vi.spyOn(platform, 'isPhone').mockReturnValue(phone)
    useDeviceTraits.setState({ traits: [...traits] })
    expect(hasKeys()).toBe(expected)
  })
})
