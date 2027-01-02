import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { pointer } from '@/__tests__/__fixtures__/phone/pointer'
import { useCoarsePointer } from '@/changes/use-coarse-pointer'

afterEach(() => {
  vi.restoreAllMocks()
})

describe('useCoarsePointer', () => {
  it.each([
    ['a finger', true],
    ['a mouse', false],
  ])('says what points: %s', (_name, coarse) => {
    pointer(coarse)
    expect(renderHook(() => useCoarsePointer()).result.current).toBe(coarse)
  })

  it('follows the pointer changing, and stops when it leaves', () => {
    const device = pointer(false)
    const hook = renderHook(() => useCoarsePointer())

    act(() => device.turn(true))
    expect(hook.result.current).toBe(true)

    hook.unmount()
    expect(device.listeners.size).toBe(0)
  })
})
