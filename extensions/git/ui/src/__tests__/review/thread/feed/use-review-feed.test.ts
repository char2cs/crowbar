import { events } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewFeed } from '@/review/thread/feed/use-review-feed'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const onMock = vi.mocked(events.on)

const EMPTY: string[] = []

beforeEach(() => {
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useReviewFeed', () => {
  const cases = [
    {
      name: 'starts with the empty value, then holds what was read',
      run: async () => {
        const read = vi.fn().mockResolvedValue(['a'])

        const { result } = renderHook(() => useReviewFeed('ws-1', read, EMPTY))
        expect(result.current).toMatchObject({ value: [], loaded: false })

        await waitFor(() => expect(result.current).toMatchObject({ value: ['a'], loaded: true }))
        expect(read).toHaveBeenCalledWith('ws-1')
      },
    },
    {
      name: 'reads again whenever git announces a review change',
      run: async () => {
        const read = vi.fn().mockResolvedValueOnce(['a']).mockResolvedValueOnce(['a', 'b'])
        const { result } = renderHook(() => useReviewFeed('ws-1', read, EMPTY))
        await waitFor(() => expect(result.current.loaded).toBe(true))

        const [name, handler] = onMock.mock.calls[0]
        act(() => handler({}))

        expect(name).toBe('git.review-changed')
        await waitFor(() => expect(result.current.value).toEqual(['a', 'b']))
      },
    },
    {
      name: 'lets the caller replace the value at once',
      run: async () => {
        const read = vi.fn().mockResolvedValue(['a'])
        const { result } = renderHook(() => useReviewFeed('ws-1', read, EMPTY))
        await waitFor(() => expect(result.current.loaded).toBe(true))

        act(() => result.current.replace(['local']))

        expect(result.current.value).toEqual(['local'])
      },
    },
    {
      name: 'drops the value of the previous workspace while the next one loads',
      run: async () => {
        const read = vi
          .fn()
          .mockResolvedValueOnce(['a'])
          .mockReturnValueOnce(new Promise(() => undefined))
        const { result, rerender } = renderHook(({ ws }) => useReviewFeed(ws, read, EMPTY), {
          initialProps: { ws: 'ws-1' },
        })
        await waitFor(() => expect(result.current.loaded).toBe(true))

        rerender({ ws: 'ws-2' })

        expect(result.current).toMatchObject({ value: [], loaded: false })
      },
    },
    {
      name: 'ignores a read that lands after unmount and unsubscribes',
      run: async () => {
        const stop = vi.fn()
        onMock.mockReturnValue(stop)
        let land: (value: string[]) => void = () => undefined
        const read = vi.fn().mockReturnValue(new Promise<string[]>((resolve) => (land = resolve)))
        const { result, unmount } = renderHook(() => useReviewFeed('ws-1', read, EMPTY))

        unmount()
        await act(async () => land(['late']))

        expect(stop).toHaveBeenCalledTimes(1)
        expect(result.current.value).toEqual([])
      },
    },
    {
      name: 'flags a failed read and clears the flag once a read lands',
      run: async () => {
        const read = vi
          .fn()
          .mockRejectedValueOnce(new Error('offline'))
          .mockResolvedValueOnce(['a'])
        const { result } = renderHook(() => useReviewFeed('ws-1', read, EMPTY))
        await waitFor(() => expect(result.current).toMatchObject({ failed: true, loaded: false }))

        act(() => onMock.mock.calls[0][1]({}))

        await waitFor(() => expect(result.current).toMatchObject({ failed: false, loaded: true }))
      },
    },
    {
      name: 'keeps its value when a read fails',
      run: async () => {
        const read = vi
          .fn()
          .mockResolvedValueOnce(['a'])
          .mockRejectedValueOnce(new Error('offline'))
        const { result } = renderHook(() => useReviewFeed('ws-1', read, EMPTY))
        await waitFor(() => expect(result.current.loaded).toBe(true))

        act(() => onMock.mock.calls[0][1]({}))
        await act(async () => {})

        expect(result.current.value).toEqual(['a'])
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})
