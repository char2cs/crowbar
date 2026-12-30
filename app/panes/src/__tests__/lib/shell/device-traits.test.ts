import { afterEach, describe, expect, it } from 'vitest'
import { hasDeviceTrait, useDeviceTraits } from '@/lib/shell/device-traits'

afterEach(() => useDeviceTraits.setState({ traits: [] }))

describe('hasDeviceTrait', () => {
  it.each([
    { traits: [], isThere: false },
    { traits: ['boldText' as const], isThere: false },
    { traits: ['boldText' as const, 'hardwareKeyboard' as const], isThere: true },
  ])('finds a keyboard among $traits: $isThere', ({ traits, isThere }) => {
    useDeviceTraits.setState({ traits })
    expect(hasDeviceTrait('hardwareKeyboard')).toBe(isThere)
  })
})
