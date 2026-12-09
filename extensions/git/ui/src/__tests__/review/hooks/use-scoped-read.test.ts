import { act, renderHook, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useScopedRead } from '@/review/hooks/use-scoped-read'

const EMPTY: string[] = []

describe('useScopedRead', () => {
  it('reads nothing without a workspace', async () => {
    const read = vi.fn()

    const { result } = renderHook(() => useScopedRead(null, undefined, read, EMPTY))
    await act(async () => {})

    expect(result.current).toEqual({ value: [], loaded: false })
    expect(read).not.toHaveBeenCalled()
  })

  it.each([
    ['a workspace', undefined, { wsId: 'ws' }],
    ['a commit of a workspace', 'abc', { wsId: 'ws', commit: 'abc' }],
  ])('reads %s', async (_name, commit, scope) => {
    const read = vi.fn().mockResolvedValue(['x'])

    const { result } = renderHook(() => useScopedRead('ws', commit, read, EMPTY))

    await waitFor(() => expect(result.current).toEqual({ value: ['x'], loaded: true }))
    expect(read).toHaveBeenCalledWith(scope)
  })

  it('drops the previous scope while the next one loads, and ignores a late answer', async () => {
    let landStale: (value: string[]) => void = () => undefined
    const read = vi
      .fn()
      .mockReturnValueOnce(new Promise<string[]>((resolve) => (landStale = resolve)))
      .mockResolvedValueOnce(['fresh'])
    const { result, rerender } = renderHook(
      ({ commit }) => useScopedRead('ws', commit, read, EMPTY),
      { initialProps: { commit: 'old' } },
    )

    rerender({ commit: 'new' })
    expect(result.current).toEqual({ value: [], loaded: false })
    await waitFor(() => expect(result.current.loaded).toBe(true))
    await act(async () => landStale(['stale']))

    expect(result.current.value).toEqual(['fresh'])
  })

  it('stays unloaded when the read fails', async () => {
    const read = vi.fn().mockRejectedValue(new Error('offline'))

    const { result } = renderHook(() => useScopedRead('ws', undefined, read, EMPTY))
    await act(async () => {})

    expect(result.current).toEqual({ value: [], loaded: false })
  })
})
