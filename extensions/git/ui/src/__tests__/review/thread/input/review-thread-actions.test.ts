import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { buildThreadActions } from '@/review/thread/input/review-thread-actions'
import type { ThreadActionContext } from '@/review/thread/model/thread-action-context'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

type Actions = ReturnType<typeof buildThreadActions>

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

function contextWith(author: string | undefined) {
  const fail = vi.fn()
  const context: ThreadActionContext = {
    wsId: 'ws1',
    resolveAuthor: async () => author,
    fail,
  }
  return { actions: buildThreadActions(context), fail }
}

function refuse(action: string) {
  requestMock.mockImplementation(async (called) => {
    if (called === action) throw new Error('refused')
    return WIRE_THREAD
  })
}

beforeEach(() => {
  requestMock.mockReset()
  requestMock.mockResolvedValue(WIRE_THREAD)
})

describe('buildThreadActions', () => {
  it.each([
    ['postThread', 'git.review-post', (a: Actions) => a.postThread(NEW_THREAD)],
    ['reply', 'git.review-reply', (a: Actions) => a.reply('t1', 'hello')],
  ])('%s acts as the resolved author and never as an agent', async (_name, action, run) => {
    const { actions, fail } = contextWith('octocat')

    await expect(run(actions)).resolves.toBe(true)

    expect(requestMock).toHaveBeenCalledWith(
      action,
      expect.objectContaining({ workspace: 'ws1', author: 'octocat', isAgent: false }),
    )
    expect(fail).toHaveBeenCalledTimes(1)
    expect(fail).toHaveBeenLastCalledWith(null)
  })

  it('posts without an author when none is known', async () => {
    const { actions } = contextWith(undefined)

    await actions.reply('t1', 'hello')

    expect(requestMock).toHaveBeenCalledWith(
      'git.review-reply',
      expect.objectContaining({ author: undefined }),
    )
  })

  it.each([
    [
      'postThread',
      'git.review-post',
      undefined,
      'Failed to post comment',
      (a: Actions) => a.postThread(NEW_THREAD),
    ],
    ['reply', 'git.review-reply', 't1', 'Failed to post reply', (a: Actions) => a.reply('t1', 'b')],
    [
      'removeMessage',
      'git.review-delete-message',
      't1',
      'Failed to delete comment',
      (a: Actions) => a.removeMessage('t1', 'm1'),
    ],
    [
      'removeThread',
      'git.review-delete-thread',
      't1',
      'Failed to delete thread',
      (a: Actions) => a.removeThread('t1'),
    ],
  ])('%s reports a refusal as %s', async (_name, action, threadId, msg, run) => {
    refuse(action)
    const { actions, fail } = contextWith('me')

    await expect(run(actions)).resolves.toBe(false)

    expect(fail).toHaveBeenLastCalledWith({ ...(threadId ? { threadId } : {}), msg })
  })

  it('reports a refused edit and rethrows it', async () => {
    refuse('git.review-edit-message')
    const { actions, fail } = contextWith('me')

    await expect(actions.edit('t1', 'm1', 'x')).rejects.toThrow('refused')

    expect(fail).toHaveBeenLastCalledWith({ threadId: 't1', msg: 'Failed to edit comment' })
  })

  it.each([
    ['resolve', true],
    ['reopen', false],
  ] as const)('%s sets resolved=%s', async (method, resolved) => {
    const { actions } = contextWith('me')

    await actions[method]('t1')

    expect(requestMock).toHaveBeenCalledWith('git.review-resolve', {
      workspace: 'ws1',
      thread: 't1',
      resolved,
    })
  })
})
