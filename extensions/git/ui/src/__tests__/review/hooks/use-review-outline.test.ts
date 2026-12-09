import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewOutline } from '@/review/hooks/use-review-outline'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)
const onMock = vi.mocked(events.on)

function outlineFile(path: string) {
  return { path, hunks: [], isPartial: false, isBinary: false }
}

beforeEach(() => {
  requestMock.mockReset()
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useReviewOutline', () => {
  it('stays empty and asks nothing without a workspace', async () => {
    const { result } = renderHook(() => useReviewOutline(null))
    await act(async () => {})

    expect(result.current).toEqual({ outline: [], loaded: false, failed: false })
    expect(requestMock).not.toHaveBeenCalled()
  })

  it('fetches the outline on mount', async () => {
    requestMock.mockResolvedValue([outlineFile('src/a.ts')])

    const { result } = renderHook(() => useReviewOutline('ws1'))

    await waitFor(() => expect(result.current.loaded).toBe(true))
    expect(requestMock).toHaveBeenCalledWith('git.diff', { workspace: 'ws1', view: 'outline' })
    expect(result.current.outline).toEqual([outlineFile('src/a.ts')])
  })

  it('fetches the outline of a commit when one is given', async () => {
    requestMock.mockResolvedValue([])

    const { result } = renderHook(() => useReviewOutline('ws1', 'abc'))

    await waitFor(() => expect(result.current.loaded).toBe(true))
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws1',
      commit: 'abc',
      view: 'outline',
    })
  })

  it('drops the previous scope outline while the next one loads', async () => {
    requestMock.mockResolvedValueOnce([outlineFile('a.ts')])
    const { result, rerender } = renderHook(({ commit }) => useReviewOutline('ws1', commit), {
      initialProps: { commit: undefined as string | undefined },
    })
    await waitFor(() => expect(result.current.loaded).toBe(true))

    requestMock.mockReturnValueOnce(new Promise(() => undefined))
    rerender({ commit: 'abc' })

    expect(result.current).toEqual({ outline: [], loaded: false, failed: false })
  })

  it('flags a failure when the outline cannot be read', async () => {
    requestMock.mockRejectedValue(new Error('no repository'))

    const { result } = renderHook(() => useReviewOutline('ws1'))
    await act(async () => {})

    expect(result.current).toEqual({ outline: [], loaded: false, failed: true })
  })

  it('reads again whenever git announces a review change', async () => {
    requestMock.mockResolvedValueOnce([]).mockResolvedValueOnce([outlineFile('a.ts')])
    const { result } = renderHook(() => useReviewOutline('ws1'))
    await waitFor(() => expect(result.current.loaded).toBe(true))

    act(() => onMock.mock.calls[0][1]({}))

    await waitFor(() => expect(result.current.outline).toHaveLength(1))
    expect(onMock.mock.calls[0][0]).toBe('git.review-changed')
  })
})
