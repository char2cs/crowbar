import { events } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useScopedRead } from '@/review/read/use-scoped-read'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const onMock = vi.mocked(events.on)

const EMPTY: string[] = []

beforeEach(() => {
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useScopedRead', () => {
  it('reads nothing without a workspace', async () => {
    const read = vi.fn()

    const { result } = renderHook(() => useScopedRead(null, undefined, read, EMPTY))
    await act(async () => {})

    expect(result.current).toMatchObject({ value: [], loaded: false, failed: false })
    expect(read).not.toHaveBeenCalled()
  })

  it.each([
    ['a workspace', undefined, { wsId: 'ws' }],
    ['a commit of a workspace', 'abc', { wsId: 'ws', commit: 'abc' }],
  ])('reads %s', async (_name, commit, scope) => {
    const read = vi.fn().mockResolvedValue(['x'])

    const { result } = renderHook(() => useScopedRead('ws', commit, read, EMPTY))

    await waitFor(() =>
      expect(result.current).toMatchObject({ value: ['x'], loaded: true, failed: false }),
    )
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
    expect(result.current).toMatchObject({ value: [], loaded: false, failed: false })
    await waitFor(() => expect(result.current.loaded).toBe(true))
    await act(async () => landStale(['stale']))

    expect(result.current.value).toEqual(['fresh'])
  })

  it('flags the failure when the read fails', async () => {
    const read = vi.fn().mockRejectedValue(new Error('offline'))

    const { result } = renderHook(() => useScopedRead('ws', undefined, read, EMPTY))
    await act(async () => {})

    expect(result.current).toMatchObject({ value: [], loaded: false, failed: true })
  })

  it('reads again when asked to after a failure', async () => {
    const read = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(['a'])
    const { result } = renderHook(() => useScopedRead('ws', undefined, read, EMPTY))
    await waitFor(() => expect(result.current.failed).toBe(true))

    act(() => result.current.reload())
    expect(result.current).toMatchObject({ value: [], loaded: false, failed: false })

    await waitFor(() => expect(result.current).toMatchObject({ value: ['a'], loaded: true }))
    expect(read).toHaveBeenCalledTimes(2)
  })

  it('reads again on a review change and unsubscribes on unmount', async () => {
    const stop = vi.fn()
    onMock.mockReturnValue(stop)
    const read = vi.fn().mockResolvedValueOnce(['a']).mockResolvedValueOnce(['b'])
    const { result, unmount } = renderHook(() => useScopedRead('ws', undefined, read, EMPTY))
    await waitFor(() => expect(result.current.loaded).toBe(true))

    act(() => onMock.mock.calls[0][1]({}))
    await waitFor(() => expect(result.current.value).toEqual(['b']))
    unmount()

    expect(onMock.mock.calls[0][0]).toBe('git.review-changed')
    expect(stop).toHaveBeenCalledTimes(2)
  })

  it('reads again when its own branch changes, not another', async () => {
    const read = vi.fn().mockResolvedValueOnce(['a']).mockResolvedValueOnce(['b'])
    const { result } = renderHook(() => useScopedRead('ws', undefined, read, EMPTY))
    await waitFor(() => expect(result.current.loaded).toBe(true))
    const announce = (threadIds?: string[]) =>
      act(() =>
        onMock.mock.calls
          .filter(([name]) => name === 'git.status-changed')
          .forEach(([, handler]) => handler({ folderKey: 'k', folderId: 'f', threadIds })),
      )

    announce(['other'])
    announce(undefined)
    expect(read).toHaveBeenCalledTimes(1)
    announce(['other', 'ws'])

    await waitFor(() => expect(result.current.value).toEqual(['b']))
  })
})
