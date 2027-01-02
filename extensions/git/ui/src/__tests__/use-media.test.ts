import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { pointer } from '@/__tests__/__fixtures__/phone/pointer'
import { useMedia } from '@/use-media'

afterEach(() => {
  vi.restoreAllMocks()
})

describe('useMedia', () => {
  it('follows the device changing, and stops when it leaves', () => {
    const device = pointer(false)
    const hook = renderHook(() => useMedia('(pointer: coarse)'))

    act(() => device.turn(true))
    expect(hook.result.current).toBe(true)

    hook.unmount()
    expect(device.listeners.size).toBe(0)
  })
})
