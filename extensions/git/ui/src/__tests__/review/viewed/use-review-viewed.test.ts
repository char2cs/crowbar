import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewViewed } from '@/review/viewed/use-review-viewed'
import { fileSignature } from '@/review/viewed/viewed-signature'
import type { GitDiff } from '@/review/file/git-diff'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)
const onMock = vi.mocked(events.on)

function file(path: string): GitDiff {
  return {
    file_path: path,
    is_new: false,
    is_deleted: false,
    is_renamed: false,
    lines: [],
    additions: 3,
    deletions: 1,
  }
}

const a = file('a.ts')
const b = file('b.ts')

beforeEach(() => {
  requestMock.mockReset()
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useReviewViewed', () => {
  const cases = [
    {
      name: 'loads the marks through git.viewed',
      run: async () => {
        requestMock.mockResolvedValue({ 'a.ts': fileSignature(a) })

        const { result } = renderHook(() => useReviewViewed('ws-1'))
        expect(result.current.loaded).toBe(false)

        await waitFor(() => expect(result.current.loaded).toBe(true))
        expect(result.current.viewed).toEqual({ 'a.ts': fileSignature(a) })
        expect(requestMock).toHaveBeenCalledWith('git.viewed', { workspace: 'ws-1' })
      },
    },
    {
      name: 'marks a batch viewed at once and keeps what git answers',
      run: async () => {
        requestMock.mockResolvedValueOnce({})
        const { result } = renderHook(() => useReviewViewed('ws-1'))
        await waitFor(() => expect(result.current.loaded).toBe(true))

        const stored = { 'a.ts': fileSignature(a), 'b.ts': fileSignature(b) }
        requestMock.mockResolvedValueOnce(stored)
        act(() => result.current.markViewed([a, b]))

        expect(result.current.viewed).toEqual(stored)
        expect(requestMock).toHaveBeenLastCalledWith('git.viewed', {
          workspace: 'ws-1',
          mark: [
            { path: 'a.ts', signature: fileSignature(a) },
            { path: 'b.ts', signature: fileSignature(b) },
          ],
        })
        await act(async () => {})
        expect(result.current.viewed).toEqual(stored)
      },
    },
    {
      name: 'unmarks files',
      run: async () => {
        requestMock.mockResolvedValueOnce({ 'a.ts': fileSignature(a), 'b.ts': fileSignature(b) })
        const { result } = renderHook(() => useReviewViewed('ws-1'))
        await waitFor(() => expect(result.current.loaded).toBe(true))

        requestMock.mockResolvedValueOnce({ 'b.ts': fileSignature(b) })
        act(() => result.current.unmarkViewed([a]))

        expect(result.current.viewed).toEqual({ 'b.ts': fileSignature(b) })
        expect(requestMock).toHaveBeenLastCalledWith('git.viewed', {
          workspace: 'ws-1',
          clear: ['a.ts'],
        })
      },
    },
    {
      name: 'puts the marks back when git refuses the change',
      run: async () => {
        requestMock.mockResolvedValueOnce({})
        const { result } = renderHook(() => useReviewViewed('ws-1'))
        await waitFor(() => expect(result.current.loaded).toBe(true))

        requestMock.mockRejectedValueOnce(new Error('refused'))
        act(() => result.current.markViewed([a]))
        expect(result.current.viewed).toEqual({ 'a.ts': fileSignature(a) })

        await waitFor(() => expect(result.current.viewed).toEqual({}))
      },
    },
    {
      name: 'reads the marks again when git announces a review change',
      run: async () => {
        requestMock.mockResolvedValueOnce({})
        const { result } = renderHook(() => useReviewViewed('ws-1'))
        await waitFor(() => expect(result.current.loaded).toBe(true))

        requestMock.mockResolvedValueOnce({ 'a.ts': fileSignature(a) })
        const [, handler] = onMock.mock.calls[0]
        act(() => handler({ workspace: 'ws-1', viewed: { 'a.ts': fileSignature(a) } }))

        await waitFor(() => expect(result.current.viewed).toEqual({ 'a.ts': fileSignature(a) }))
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})
