import { request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewThreadActions } from '@/review/hooks/use-review-thread-actions'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

type Actions = ReturnType<typeof useReviewThreadActions>

const WIRE_THREAD = {
  id: 't1',
  filePath: 'a.ts',
  lineNumber: 4,
  startLine: 4,
  endLine: 4,
  side: 'right',
  status: 'open',
  createdAt: 'c',
  messages: [],
}

const NEW_THREAD = {
  filePath: 'a.ts',
  line: 4,
  startLine: 4,
  endLine: 4,
  side: 'new' as const,
  body: 'b',
}

function answerWith(identity: object | Error) {
  requestMock.mockImplementation(async (action) => {
    if (action === 'git.identity') {
      if (identity instanceof Error) throw identity
      return identity
    }
    return WIRE_THREAD
  })
}

function lastCall(action: string): object | undefined {
  return requestMock.mock.calls.filter(([called]) => called === action).at(-1)?.[1] as
    object | undefined
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('useReviewThreadActions', () => {
  it('posts a thread as the signed-in login, never as an agent', async () => {
    answerWith({ login: 'octocat', displayName: 'The Octocat', avatarUrl: '' })
    const { result } = renderHook(() => useReviewThreadActions('ws1'))

    let posted = false
    await act(async () => {
      posted = await result.current.postThread(NEW_THREAD)
    })

    expect(posted).toBe(true)
    expect(lastCall('git.review-post')).toMatchObject({
      workspace: 'ws1',
      author: 'octocat',
      isAgent: false,
      side: 'right',
      lineNumber: 4,
    })
  })

  it('falls back to the display name, then to no author', async () => {
    answerWith({ login: '', displayName: 'Mona', avatarUrl: '' })
    const named = renderHook(() => useReviewThreadActions('ws-name'))
    await act(async () => void (await named.result.current.reply('t1', 'hello')))
    expect(lastCall('git.review-reply')).toMatchObject({ author: 'Mona', body: 'hello' })

    answerWith(new Error('no token'))
    const anonymous = renderHook(() => useReviewThreadActions('ws-anon'))
    await act(async () => void (await anonymous.result.current.reply('t1', 'hello')))
    expect(lastCall('git.review-reply')).toMatchObject({ workspace: 'ws-anon', author: undefined })
  })

  it.each<[string, string, string, string | undefined, (actions: Actions) => Promise<unknown>]>([
    [
      'posting a thread',
      'git.review-post',
      'Failed to post comment',
      undefined,
      (a) => a.postThread(NEW_THREAD),
    ],
    ['replying', 'git.review-reply', 'Failed to post reply', 't1', (a) => a.reply('t1', 'b')],
    [
      'deleting a message',
      'git.review-delete-message',
      'Failed to delete comment',
      't1',
      (a) => a.removeMessage('t1', 'm1'),
    ],
    [
      'deleting a thread',
      'git.review-delete-thread',
      'Failed to delete thread',
      't1',
      (a) => a.removeThread('t1'),
    ],
  ])('reports a refused action while %s', async (_name, action, msg, threadId, run) => {
    requestMock.mockImplementation(async (called) => {
      if (called === action) throw new Error('refused')
      return WIRE_THREAD
    })
    const { result } = renderHook(() => useReviewThreadActions('ws1'))

    await act(async () => void (await run(result.current)))

    expect(result.current.error).toEqual({ threadId, msg })
    act(() => result.current.clearError())
    expect(result.current.error).toBeNull()
  })

  it('reports a refused edit and rethrows it', async () => {
    requestMock.mockImplementation(async (called) => {
      if (called === 'git.review-edit-message') throw new Error('refused')
      return WIRE_THREAD
    })
    const { result } = renderHook(() => useReviewThreadActions('ws1'))

    await act(async () => {
      await expect(result.current.edit('t1', 'm1', 'x')).rejects.toThrow('refused')
    })

    expect(result.current.error).toEqual({ threadId: 't1', msg: 'Failed to edit comment' })
  })

  it.each([
    ['resolve', true],
    ['reopen', false],
  ] as const)('%s sets resolved=%s', async (method, resolved) => {
    answerWith({ login: 'me', displayName: 'me', avatarUrl: '' })
    const { result } = renderHook(() => useReviewThreadActions('ws1'))

    await act(async () => result.current[method]('t1'))

    expect(lastCall('git.review-resolve')).toEqual({ workspace: 'ws1', thread: 't1', resolved })
  })

  it('exposes the signed-in identity once known', async () => {
    answerWith({ login: 'octocat', displayName: 'O', avatarUrl: '' })
    const { result } = renderHook(() => useReviewThreadActions('ws-identity'))

    await waitFor(() => expect(result.current.identity?.login).toBe('octocat'))
  })
})
