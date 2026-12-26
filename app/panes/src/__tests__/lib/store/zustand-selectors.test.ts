import { renderHook } from '@testing-library/react'
import { create } from 'zustand'
import { describe, expect, it } from 'vitest'
import { createSelectors } from '@/lib/store/zustand-selectors'

describe('createSelectors', () => {
  it.each([
    ['count', 1],
    ['name', 'a'],
  ])('exposes a selector hook for %s', (field, expected) => {
    const store = createSelectors(create(() => ({ count: 1, name: 'a' })))
    const { result } = renderHook(() => (store.use as Record<string, () => unknown>)[field]())
    expect(result.current).toBe(expected)
  })
})
