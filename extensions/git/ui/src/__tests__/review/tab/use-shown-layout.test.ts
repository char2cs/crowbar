import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { pointer } from '@/__tests__/__fixtures__/phone/pointer'
import { useShownLayout } from '@/review/tab/use-shown-layout'

afterEach(() => {
  vi.restoreAllMocks()
})

describe('useShownLayout', () => {
  it.each([
    { place: 'a phone', narrow: true, chosen: 'split', expected: { shown: 'unified' } },
    { place: 'a phone', narrow: true, chosen: 'unified', expected: { shown: 'unified' } },
    {
      place: 'a wide page',
      narrow: false,
      chosen: 'split',
      expected: { shown: 'split', choice: 'split' },
    },
  ] as const)('shows $expected on $place for $chosen', ({ narrow, chosen, expected }) => {
    pointer(narrow)
    expect(renderHook(() => useShownLayout(chosen)).result.current).toEqual(expected)
  })
})
