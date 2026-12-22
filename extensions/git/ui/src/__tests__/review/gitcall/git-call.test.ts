import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { callGit, GIT_ACTION } from '@/review/gitcall/git-call'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

beforeEach(() => {
  requestMock.mockReset()
})

describe('callGit', () => {
  it('sends the action with its args through the page SDK and returns the answer', async () => {
    requestMock.mockResolvedValueOnce({ ok: 1 })

    await expect(callGit(GIT_ACTION.identity, { workspace: 'ws' })).resolves.toEqual({ ok: 1 })
    expect(requestMock).toHaveBeenCalledWith('git.identity', { workspace: 'ws' })
  })

  it('lets a refusal reject to the caller', async () => {
    requestMock.mockRejectedValueOnce(new Error('refused'))

    await expect(callGit(GIT_ACTION.diff, {})).rejects.toThrow('refused')
  })
})

describe('GIT_ACTION', () => {
  it.each([
    ['diff', 'git.diff'],
    ['log', 'git.log'],
    ['identity', 'git.identity'],
    ['viewed', 'git.viewed'],
    ['reviewList', 'git.review-list'],
    ['reviewPost', 'git.review-post'],
    ['reviewReply', 'git.review-reply'],
    ['reviewResolve', 'git.review-resolve'],
    ['reviewDeleteThread', 'git.review-delete-thread'],
    ['reviewDeleteMessage', 'git.review-delete-message'],
    ['reviewEditMessage', 'git.review-edit-message'],
    ['reviewSearch', 'git.review-search'],
  ] as const)('names %s as %s', (key, action) => {
    expect(GIT_ACTION[key]).toBe(action)
  })
})
