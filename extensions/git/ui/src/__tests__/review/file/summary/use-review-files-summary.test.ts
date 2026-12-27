import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewFilesSummary } from '@/review/file/summary/use-review-files-summary'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)
const onMock = vi.mocked(events.on)

function summary(path: string, status = 'modified') {
  return { path, status, additions: 2, deletions: 1, uncommitted: false, staged: false }
}

beforeEach(() => {
  requestMock.mockReset()
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useReviewFilesSummary', () => {
  const cases = [
    {
      name: 'stays empty and asks nothing without a workspace',
      run: async () => {
        const { result } = renderHook(() => useReviewFilesSummary(null))
        await act(async () => {})

        expect(result.current).toMatchObject({ files: [], loaded: false, failed: false })
        expect(requestMock).not.toHaveBeenCalled()
      },
    },
    {
      name: 'loads the changed files of the workspace as diffs',
      run: async () => {
        requestMock.mockResolvedValue([summary('src/a.ts'), summary('src/b.ts', 'added')])

        const { result } = renderHook(() => useReviewFilesSummary('ws1'))
        expect(result.current.loaded).toBe(false)

        await waitFor(() => expect(result.current.loaded).toBe(true))
        expect(requestMock).toHaveBeenCalledWith('git.diff', { workspace: 'ws1', view: 'files' })
        expect(result.current.files.map((f) => [f.file_path, f.is_new])).toEqual([
          ['src/a.ts', false],
          ['src/b.ts', true],
        ])
      },
    },
    {
      name: 'asks for the files of a commit when one is given',
      run: async () => {
        requestMock.mockResolvedValue([summary('c.ts')])

        const { result } = renderHook(() => useReviewFilesSummary('ws1', 'abc123'))

        await waitFor(() => expect(result.current.loaded).toBe(true))
        expect(requestMock).toHaveBeenCalledWith('git.diff', {
          workspace: 'ws1',
          commit: 'abc123',
          view: 'files',
        })
      },
    },
    {
      name: 'drops the files of the previous scope while the next one loads',
      run: async () => {
        requestMock.mockResolvedValueOnce([summary('a.ts')])
        const { result, rerender } = renderHook(
          ({ commit }) => useReviewFilesSummary('ws1', commit),
          {
            initialProps: { commit: undefined as string | undefined },
          },
        )
        await waitFor(() => expect(result.current.loaded).toBe(true))

        requestMock.mockReturnValueOnce(new Promise(() => undefined))
        rerender({ commit: 'abc' })

        expect(result.current).toMatchObject({ files: [], loaded: false, failed: false })
      },
    },
    {
      name: 'ignores an answer that arrives after the scope changed',
      run: async () => {
        let answerStale: (files: unknown) => void = () => undefined
        requestMock.mockReturnValueOnce(new Promise((resolve) => (answerStale = resolve)))
        const { result, rerender } = renderHook(
          ({ commit }) => useReviewFilesSummary('ws1', commit),
          {
            initialProps: { commit: 'old' as string | undefined },
          },
        )

        requestMock.mockResolvedValueOnce([summary('fresh.ts')])
        rerender({ commit: 'new' })
        await waitFor(() => expect(result.current.loaded).toBe(true))
        await act(async () => answerStale([summary('stale.ts')]))

        expect(result.current.files.map((f) => f.file_path)).toEqual(['fresh.ts'])
      },
    },
    {
      name: 'flags a failure when the files cannot be read',
      run: async () => {
        requestMock.mockRejectedValue(new Error('no repository'))

        const { result } = renderHook(() => useReviewFilesSummary('ws1'))
        await act(async () => {})

        expect(result.current).toMatchObject({ files: [], loaded: false, failed: true })
      },
    },
    {
      name: 'reads again whenever git announces a review change',
      run: async () => {
        requestMock.mockResolvedValueOnce([]).mockResolvedValueOnce([summary('a.ts')])
        const { result } = renderHook(() => useReviewFilesSummary('ws1'))
        await waitFor(() => expect(result.current.loaded).toBe(true))

        act(() => onMock.mock.calls[0][1]({}))

        await waitFor(() => expect(result.current.files).toHaveLength(1))
        expect(onMock.mock.calls[0][0]).toBe('git.review-changed')
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})
