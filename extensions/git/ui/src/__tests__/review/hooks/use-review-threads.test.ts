import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewThreads } from '@/review/hooks/use-review-threads'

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
  act(() => handler({ workspace: 'ws-1', viewed: {} }))
}

beforeEach(() => {
  requestMock.mockReset()
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useReviewThreads', () => {
  it('starts empty, then lists the threads of the workspace', async () => {
    requestMock.mockResolvedValue([wireThread('t1')])

    const { result } = renderHook(() => useReviewThreads('ws-1'))
    expect(result.current).toEqual([])

    await waitFor(() => expect(result.current.map((t) => t.id)).toEqual(['t1']))
    expect(requestMock).toHaveBeenCalledWith('git.review-list', { workspace: 'ws-1' })
  })

  it('lists again when git announces a review change', async () => {
    requestMock.mockResolvedValueOnce([wireThread('t1')])
    const { result } = renderHook(() => useReviewThreads('ws-1'))
    await waitFor(() => expect(result.current).toHaveLength(1))
    expect(onMock).toHaveBeenCalledWith('git.review-changed', expect.any(Function))

    requestMock.mockResolvedValueOnce([wireThread('t1'), wireThread('t2')])
    announce()

    await waitFor(() => expect(result.current.map((t) => t.id)).toEqual(['t1', 't2']))
  })

  it('drops the previous workspace threads when the workspace changes', async () => {
    requestMock.mockImplementation(async (_action, args) =>
      (args as { workspace: string }).workspace === 'ws-1' ? [wireThread('t1')] : [],
    )
    const { result, rerender } = renderHook(({ ws }) => useReviewThreads(ws), {
      initialProps: { ws: 'ws-1' },
    })
    await waitFor(() => expect(result.current).toHaveLength(1))

    rerender({ ws: 'ws-2' })

    expect(result.current).toEqual([])
  })

  it('unsubscribes on unmount', async () => {
    const stop = vi.fn()
    onMock.mockReturnValue(stop)
    requestMock.mockResolvedValue([])
    const { unmount } = renderHook(() => useReviewThreads('ws-1'))

    unmount()

    expect(stop).toHaveBeenCalledTimes(1)
  })

  it('keeps the threads it has when a read fails', async () => {
    requestMock.mockResolvedValueOnce([wireThread('t1')])
    const { result } = renderHook(() => useReviewThreads('ws-1'))
    await waitFor(() => expect(result.current).toHaveLength(1))

    requestMock.mockRejectedValueOnce(new Error('offline'))
    announce()
    await act(async () => {})

    expect(result.current.map((t) => t.id)).toEqual(['t1'])
  })
})
