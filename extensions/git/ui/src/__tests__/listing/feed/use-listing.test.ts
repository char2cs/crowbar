import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { DiffScope } from '@/listing/diff-scope'
import { useListing } from '@/listing/feed/use-listing'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)
const onMock = vi.mocked(events.on)

function page(...paths: string[]) {
  return { files: paths.map((path) => ({ path, status: 'modified' })), next: null }
}

function follow(scope: DiffScope | null) {
  return renderHook(({ at }) => useListing(at), { initialProps: { at: scope } })
}

function announceStatus(threadId: string) {
  act(() =>
    onMock.mock.calls
      .filter(([name]) => name === 'git.status-changed')
      .forEach(([, handler]) => handler({ folderId: 'f', threadIds: [threadId] })),
  )
}

beforeEach(() => {
  requestMock.mockReset()
  requestMock.mockResolvedValue(page('a.ts'))
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useListing', () => {
  it('asks for nothing without a scope', () => {
    const { result } = follow(null)

    expect(result.current).toMatchObject({ files: [], loaded: false, complete: false })
    expect(requestMock).not.toHaveBeenCalled()
  })

  it.each([
    { name: 'the branch', scope: { wsId: 'w' }, asked: { workspace: 'w' } },
    {
      name: 'a commit',
      scope: { wsId: 'w', commit: 'c1' },
      asked: { workspace: 'w', commit: 'c1' },
    },
    {
      name: 'what is not committed',
      scope: { wsId: 'w', uncommitted: true },
      asked: { workspace: 'w', uncommitted: true },
    },
  ])('lists the files of $name', async ({ scope, asked }) => {
    const { result } = follow(scope)

    await waitFor(() => expect(result.current.complete).toBe(true))

    expect(result.current.files.map((file) => file.path)).toEqual(['a.ts'])
    expect(requestMock).toHaveBeenCalledWith('git.diff', { ...asked, view: 'files' })
  })

  it.each([undefined, 'c1'])(
    'reads again when the computer is back (commit %s)',
    async (commit) => {
      requestMock.mockRejectedValueOnce(new Error('offline'))
      const { result } = follow({ wsId: 'w', commit })
      await waitFor(() => expect(result.current.failed).toBe(true))

      act(() =>
        onMock.mock.calls
          .filter(([name]) => name === 'computer.back')
          .forEach(([, handler]) => handler(null)),
      )

      await waitFor(() => expect(result.current.complete).toBe(true))
      expect(result.current.failed).toBe(false)
    },
  )

  it('reads again when its own branch changes or on request, not for another branch', async () => {
    const { result } = follow({ wsId: 'w' })
    await waitFor(() => expect(result.current.complete).toBe(true))

    announceStatus('other')
    expect(requestMock).toHaveBeenCalledTimes(1)
    requestMock.mockResolvedValue(page('b.ts'))
    announceStatus('w')
    await waitFor(() => expect(result.current.files.map((file) => file.path)).toEqual(['b.ts']))
    act(() => result.current.refresh())

    await waitFor(() => expect(requestMock).toHaveBeenCalledTimes(3))
  })

  it('does not follow the branch while it lists a commit', async () => {
    const { result } = follow({ wsId: 'w', commit: 'c1' })
    await waitFor(() => expect(result.current.complete).toBe(true))

    expect(onMock.mock.calls.map(([name]) => name)).toEqual(['computer.back'])
  })

  it('shows nothing of the previous scope', async () => {
    let answerLate: (value: unknown) => void = () => undefined
    requestMock.mockReturnValueOnce(new Promise((resolve) => (answerLate = resolve)))
    const { result, rerender } = follow({ wsId: 'w', commit: 'old' })
    requestMock.mockResolvedValue(page('new.ts'))
    rerender({ at: { wsId: 'w', commit: 'new' } })
    expect(result.current.files).toEqual([])
    await waitFor(() => expect(result.current.complete).toBe(true))

    await act(async () => answerLate(page('old.ts')))

    expect(result.current.files.map((file) => file.path)).toEqual(['new.ts'])
  })
})
