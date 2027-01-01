import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewThreads } from '@/review/thread/use-review-threads'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)
const onMock = vi.mocked(events.on)

function wireThread(id: string) {
  return {
    id,
    filePath: 'a.ts',
    lineNumber: 1,
    startLine: 1,
    endLine: 1,
    side: 'right',
    status: 'open',
    createdAt: 'c',
    messages: [{ id: `${id}-m`, isAgent: false, body: id, createdAt: 'c' }],
  }
}

function announce(): void {
  const [, handler] = onMock.mock.calls[0]
  act(() => handler({ workspace: 'ws-1' }))
}

beforeEach(() => {
  requestMock.mockReset()
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useReviewThreads', () => {
  const cases = [
    {
      name: 'starts empty, then lists the threads of the workspace',
      run: async () => {
        requestMock.mockResolvedValue([wireThread('t1')])

        const { result } = renderHook(() => useReviewThreads('ws-1'))
        expect(result.current).toEqual([])

        await waitFor(() => expect(result.current.map((t) => t.id)).toEqual(['t1']))
        expect(requestMock).toHaveBeenCalledWith('git.review-list', { workspace: 'ws-1' })
      },
    },
    {
      name: 'lists again when git announces a review change',
      run: async () => {
        requestMock.mockResolvedValueOnce([wireThread('t1')])
        const { result } = renderHook(() => useReviewThreads('ws-1'))
        await waitFor(() => expect(result.current).toHaveLength(1))
        expect(onMock).toHaveBeenCalledWith('git.review-changed', expect.any(Function))

        requestMock.mockResolvedValueOnce([wireThread('t1'), wireThread('t2')])
        announce()

        await waitFor(() => expect(result.current.map((t) => t.id)).toEqual(['t1', 't2']))
      },
    },
    {
      name: 'lists again when the computer is back',
      run: async () => {
        requestMock.mockRejectedValueOnce(new Error('offline'))
        const { result } = renderHook(() => useReviewThreads('ws-1'))
        await act(async () => {})

        requestMock.mockResolvedValueOnce([wireThread('t1')])
        act(() => onMock.mock.calls.find(([name]) => name === 'computer.back')?.[1](null))

        await waitFor(() => expect(result.current.map((t) => t.id)).toEqual(['t1']))
      },
    },
    {
      name: 'drops the previous workspace threads when the workspace changes',
      run: async () => {
        requestMock.mockImplementation(async (_action, args) =>
          (args as { workspace: string }).workspace === 'ws-1' ? [wireThread('t1')] : [],
        )
        const { result, rerender } = renderHook(({ ws }) => useReviewThreads(ws), {
          initialProps: { ws: 'ws-1' },
        })
        await waitFor(() => expect(result.current).toHaveLength(1))

        rerender({ ws: 'ws-2' })

        expect(result.current).toEqual([])
      },
    },
    {
      name: 'does not list again when only viewed marks changed',
      run: async () => {
        requestMock.mockResolvedValue([])
        renderHook(() => useReviewThreads('ws-1'))

        act(() => onMock.mock.calls[0][1]({ workspace: 'ws-1', cleared: ['a.ts'] }))
        await act(async () => {})

        expect(requestMock).toHaveBeenCalledTimes(1)
      },
    },
    {
      name: 'ignores a read that lands after unmount and unsubscribes',
      run: async () => {
        const stop = vi.fn()
        onMock.mockReturnValue(stop)
        let land: (threads: object[]) => void = () => undefined
        requestMock.mockReturnValue(new Promise((resolve) => (land = resolve)))
        const { result, unmount } = renderHook(() => useReviewThreads('ws-1'))

        unmount()
        await act(async () => land([wireThread('late')]))

        expect(stop).toHaveBeenCalledTimes(onMock.mock.calls.length)
        expect(result.current).toEqual([])
      },
    },
    {
      name: 'keeps the threads it has when a read fails',
      run: async () => {
        requestMock.mockResolvedValueOnce([wireThread('t1')])
        const { result } = renderHook(() => useReviewThreads('ws-1'))
        await waitFor(() => expect(result.current).toHaveLength(1))

        requestMock.mockRejectedValueOnce(new Error('offline'))
        announce()
        await act(async () => {})

        expect(result.current.map((t) => t.id)).toEqual(['t1'])
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})
