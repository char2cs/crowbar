import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useChanges } from '@/changes/feed/use-changes'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)
const onMock = vi.mocked(events.on)

function serve(branch: string) {
  requestMock.mockResolvedValue({ branch, parent: null, threads: {}, merge: null, error: null })
}

function announce(event: string, payload: object) {
  act(() =>
    onMock.mock.calls.filter(([name]) => name === event).forEach(([, handler]) => handler(payload)),
  )
}

async function follow(branch: string) {
  serve(branch)
  const view = renderHook(({ id }) => useChanges(id), { initialProps: { id: 'f1' } })
  await waitFor(() => expect(view.result.current.status?.branch).toBe(branch))
  return view
}

beforeEach(() => {
  requestMock.mockReset()
  onMock.mockReset()
  onMock.mockReturnValue(() => {})
})

describe('useChanges', () => {
  it('reads the status of the folder', async () => {
    await follow('feature')
    expect(requestMock).toHaveBeenCalledWith('git.status', { workspace: 'f1' })
  })

  it('recovers from a first read that failed once the computer is back', async () => {
    requestMock.mockRejectedValue(new Error('offline'))
    const { result } = renderHook(() => useChanges('f1'))
    await waitFor(() => expect(result.current.failed).toBe(true))
    serve('feature')
    announce('computer.back', {})
    await waitFor(() => expect(result.current.status?.branch).toBe('feature'))
    expect(result.current.failed).toBe(false)
  })

  it('shows no stale folder after a switch', async () => {
    const { result, rerender } = await follow('first')
    serve('second')
    rerender({ id: 'f2' })
    expect(result.current.status).toBeNull()
    await waitFor(() => expect(result.current.status?.branch).toBe('second'))
  })

  it.each([
    { name: 'its comments change', event: 'git.review-changed', payload: { workspace: 'o' } },
    { name: 'its files change', event: 'git.status-changed', payload: { folderId: 'f1' } },
    { name: 'its computer is back', event: 'computer.back', payload: {} },
  ])('reads again when $name', async ({ event, payload }) => {
    const { result } = await follow('feature')
    serve('renamed')
    announce(event, payload)
    await waitFor(() => expect(result.current.status?.branch).toBe('renamed'))
  })

  it.each([
    {
      name: 'files are marked as viewed',
      event: 'git.review-changed',
      payload: { workspace: 'o', cleared: ['a'] },
    },
    { name: 'another folder changes', event: 'git.status-changed', payload: { folderId: 'f2' } },
  ])('reads nothing when $name', async ({ event, payload }) => {
    await follow('feature')
    announce(event, payload)
    expect(requestMock).toHaveBeenCalledTimes(1)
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
})
