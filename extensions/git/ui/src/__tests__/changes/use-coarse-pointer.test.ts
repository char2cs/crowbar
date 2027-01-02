import { renderHook } from '@testing-library/react'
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
})
