import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { isCoarsePointer, useCoarsePointer } from '@/lib/interaction/coarse-pointer'

type Pointer = 'coarse' | 'fine'

function pointWith(pointer: Pointer) {
  const query = Object.assign(new EventTarget(), {
    matches: pointer === 'coarse',
    media: '(pointer: coarse)',
  })
  vi.spyOn(window, 'matchMedia').mockReturnValue(query as unknown as MediaQueryList)
  return (next: Pointer) => {
    query.matches = next === 'coarse'
    query.dispatchEvent(new Event('change'))
  }
}

afterEach(() => vi.restoreAllMocks())

describe('the pointer', () => {
  it.each([
    ['a finger', 'coarse', true],
    ['a mouse', 'fine', false],
  ] as const)('tells %s', (_name, pointer, coarse) => {
    pointWith(pointer)
    expect(isCoarsePointer()).toBe(coarse)
  })

  it('follows a mouse that is plugged in and out', () => {
    const point = pointWith('coarse')
    const { result } = renderHook(useCoarsePointer)
    expect(result.current).toBe(true)
    act(() => point('fine'))
    expect(result.current).toBe(false)
  })
})
