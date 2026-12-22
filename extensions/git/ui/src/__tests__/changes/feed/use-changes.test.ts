import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useChanges } from '@/changes/feed/use-changes'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)
const onMock = vi.mocked(events.on)

function status(branch: string) {
  return { branch, parent: null, files: [], threads: {}, merge: null, error: null }
}

function serve(branch: string, viewed: object | null = null) {
  requestMock.mockImplementation(async (action) =>
    action === 'git.status' ? status(branch) : viewed,
  )
}

beforeEach(() => {
  requestMock.mockReset()
  onMock.mockReset()
  onMock.mockReturnValue(() => {})
})

describe('useChanges', () => {
  it.each([
    ['marks', { 'a.ts': 's' }, { 'a.ts': 's' }],
    ['no marks', null, {}],
  ])('reads the status and %s of the folder', async (_name, served, expected) => {
    serve('feature', served)
    const { result } = renderHook(() => useChanges('f1'))
    await waitFor(() => expect(result.current.status?.branch).toBe('feature'))
    expect(result.current.viewed).toEqual(expected)
    expect(requestMock).toHaveBeenCalledWith('git.status', { workspace: 'f1' })
  })

  it('reads nothing without a folder and shows no stale folder after a switch', async () => {
    serve('first')
    const { result, rerender } = renderHook(({ id }) => useChanges(id), {
      initialProps: { id: 'f1' as string | null },
    })
    await waitFor(() => expect(result.current.status?.branch).toBe('first'))
    rerender({ id: null })
    expect(result.current.status).toBeNull()
    expect(requestMock).toHaveBeenCalledTimes(2)
  })

  it('reads again when the review changes', async () => {
    serve('feature')
    const { result } = renderHook(() => useChanges('f1'))
    await waitFor(() => expect(result.current.status).not.toBeNull())
    serve('renamed')
    act(() => onMock.mock.calls[0][1](null))
    await waitFor(() => expect(result.current.status?.branch).toBe('renamed'))
  })

  it('reads again when the status of its own folder changes, not of another', async () => {
    serve('feature')
    const { result } = renderHook(() => useChanges('f1'))
    await waitFor(() => expect(result.current.status).not.toBeNull())
    const announce = (folderId: string) =>
      act(() =>
        onMock.mock.calls
          .filter(([name]) => name === 'git.status-changed')
          .forEach(([, handler]) => handler({ folderKey: `key-${folderId}`, folderId })),
      )
    serve('renamed')

    announce('f2')
    expect(requestMock).toHaveBeenCalledTimes(2)
    announce('f1')

    await waitFor(() => expect(result.current.status?.branch).toBe('renamed'))
  })

  it('reports a failed read and a refresh recovers', async () => {
    requestMock.mockRejectedValue(new Error('boom'))
    const { result } = renderHook(() => useChanges('f1'))
    await waitFor(() => expect(result.current.failed).toBe(true))
    serve('feature')
    act(() => result.current.refresh())
    await waitFor(() => expect(result.current.failed).toBe(false))
    expect(result.current.status?.branch).toBe('feature')
  })

  it('replaces the viewed marks it shows', async () => {
    serve('feature')
    const { result } = renderHook(() => useChanges('f1'))
    await waitFor(() => expect(result.current.status).not.toBeNull())
    act(() => result.current.replaceViewed({ 'b.ts': 's' }))
    expect(result.current.viewed).toEqual({ 'b.ts': 's' })
  })
})
