import { request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewThreadActions } from '@/review/thread/action/use-review-thread-actions'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: () => () => {} } }))

const requestMock = vi.mocked(request)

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
    if (action !== 'git.identity') return WIRE_THREAD
    if (identity instanceof Error) throw identity
    return identity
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
  it('posts a thread as the signed-in login', async () => {
    answerWith({ login: 'octocat', displayName: 'The Octocat', avatarUrl: '' })
    const { result } = renderHook(() => useReviewThreadActions('ws-login'))

    await act(async () => void (await result.current.postThread(NEW_THREAD)))

    expect(lastCall('git.review-post')).toMatchObject({
      workspace: 'ws-login',
      author: 'octocat',
      isAgent: false,
      side: 'right',
      lineNumber: 4,
    })
  })

  it.each([
    ['the display name when there is no login', { login: '', displayName: 'Mona' }, 'Mona'],
    ['no author when git cannot tell who the user is', new Error('no token'), undefined],
  ])('replies with %s', async (_name, identity, author) => {
    answerWith(identity instanceof Error ? identity : { ...identity, avatarUrl: '' })
    const { result } = renderHook(() => useReviewThreadActions(`ws-${author}`))

    await act(async () => void (await result.current.reply('t1', 'hello')))

    expect(lastCall('git.review-reply')).toMatchObject({ author, body: 'hello' })
  })

  it('shows a refusal on the error and clears it on demand', async () => {
    requestMock.mockRejectedValue(new Error('refused'))
    const { result } = renderHook(() => useReviewThreadActions('ws-error'))

    await act(async () => void (await result.current.removeThread('t1')))
    expect(result.current.error).toEqual({ threadId: 't1', msg: 'Failed to delete thread' })

    act(() => result.current.clearError())
    expect(result.current.error).toBeNull()
  })

  it('exposes the signed-in identity once known', async () => {
    answerWith({ login: 'octocat', displayName: 'O', avatarUrl: '' })
    const { result } = renderHook(() => useReviewThreadActions('ws-identity'))

    await waitFor(() => expect(result.current.identity?.login).toBe('octocat'))
  })
})
