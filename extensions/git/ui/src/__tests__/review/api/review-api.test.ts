import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  deleteMessage,
  deleteThread,
  editMessage,
  getReviewFiles,
  listThreads,
  mapThread,
  openThread,
  replyToThread,
  setThreadResolved,
} from '@/review/api/review-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

function wireThread(overrides: Record<string, unknown> = {}) {
  return {
    id: 't1',
    filePath: 'README.md',
    lineNumber: 10,
    startLine: 8,
    endLine: 12,
    side: 'right',
    status: 'open',
    createdAt: '2026-01-01T00:00:00Z',
    messages: [
      {
        id: 'm0',
        author: 'char2cs',
        isAgent: false,
        body: 'root',
        createdAt: '2026-01-01T00:00:00Z',
      },
    ],
    ...overrides,
  }
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('mapThread', () => {
  it('maps the wire thread: status to isResolved, left/right to old/new, messages in order', () => {
    const result = mapThread(
      wireThread({
        side: 'left',
        status: 'resolved',
        messages: [
          { id: 'm0', author: 'char2cs', isAgent: false, body: 'hi', createdAt: 'c0' },
          { id: 'm1', author: 'claude', isAgent: true, body: 'done', createdAt: 'c1' },
        ],
      }) as never,
    )

    expect(result).toMatchObject({
      id: 't1',
      filePath: 'README.md',
      lineNumber: 10,
      side: 'old',
      isResolved: true,
    })
    expect(result.messages.map((m) => [m.id, m.author, m.isAgent, m.body])).toEqual([
      ['m0', 'char2cs', false, 'hi'],
      ['m1', 'claude', true, 'done'],
    ])
  })

  it.each([
    ['right', 'new'],
    ['left', 'old'],
  ])('reads wire side %s as %s', (wire, side) => {
    expect(mapThread(wireThread({ side: wire }) as never).side).toBe(side)
  })

  it.each([
    ['open', false],
    ['resolved', true],
  ])('derives isResolved from status %s', (status, resolved) => {
    expect(mapThread(wireThread({ status }) as never).isResolved).toBe(resolved)
  })

  it('falls back startLine and endLine to the line when the wire sends 0', () => {
    const result = mapThread(wireThread({ lineNumber: 5, startLine: 0, endLine: 0 }) as never)

    expect([result.lineNumber, result.startLine, result.endLine]).toEqual([5, 5, 5])
  })

  it('yields no messages when the wire sends null', () => {
    expect(mapThread(wireThread({ messages: null }) as never).messages).toEqual([])
  })

  it('carries attribution and the avatar, and leaves them undefined when empty', () => {
    const attributed = mapThread(
      wireThread({
        messages: [
          {
            id: 'm0',
            isAgent: true,
            body: 'x',
            createdAt: 'c0',
            providerId: 'zeta-cli',
            chatId: 'chat-1',
            avatarUrl: 'data:image/png;base64,AA',
          },
        ],
      }) as never,
    )
    expect(attributed.messages[0]).toMatchObject({
      author: null,
      providerId: 'zeta-cli',
      chatId: 'chat-1',
      avatarUrl: 'data:image/png;base64,AA',
    })

    const bare = mapThread(
      wireThread({
        messages: [
          { id: 'm0', isAgent: false, body: 'x', createdAt: 'c0', providerId: '', chatId: '' },
        ],
      }) as never,
    )
    expect(bare.messages[0].providerId).toBeUndefined()
    expect(bare.messages[0].chatId).toBeUndefined()
    expect(bare.messages[0].avatarUrl).toBeUndefined()
  })
})

describe('review-api requests', () => {
  it('listThreads reads git.review-list and maps every thread, null as none', async () => {
    requestMock.mockResolvedValueOnce([wireThread({ id: 'a' }), wireThread({ id: 'b' })])
    expect((await listThreads('ws-1')).map((t) => t.id)).toEqual(['a', 'b'])
    expect(requestMock).toHaveBeenCalledWith('git.review-list', { workspace: 'ws-1' })

    requestMock.mockResolvedValueOnce(null)
    expect(await listThreads('ws-1')).toEqual([])
  })

  it('getReviewFiles asks git.diff for the files, scoped to a commit when given', async () => {
    requestMock.mockResolvedValueOnce([{ path: 'a.ts', status: 'modified' }])
    await expect(getReviewFiles({ wsId: 'ws-1' })).resolves.toEqual([
      { path: 'a.ts', status: 'modified' },
    ])
    expect(requestMock).toHaveBeenLastCalledWith('git.diff', { workspace: 'ws-1', view: 'files' })

    requestMock.mockResolvedValueOnce(null)
    await expect(getReviewFiles({ wsId: 'ws-1', commit: 'abc' })).resolves.toEqual([])
    expect(requestMock).toHaveBeenLastCalledWith('git.diff', {
      workspace: 'ws-1',
      commit: 'abc',
      view: 'files',
    })
  })

  it('openThread posts the anchor with the wire side and returns the mapped thread', async () => {
    requestMock.mockResolvedValueOnce(wireThread({ id: 't9', side: 'left' }))

    const thread = await openThread('ws-3', {
      filePath: 'README.md',
      line: 10,
      startLine: 8,
      endLine: 12,
      side: 'old',
      author: 'me',
      isAgent: false,
      body: 'note',
    })

    expect(requestMock).toHaveBeenCalledWith('git.review-post', {
      workspace: 'ws-3',
      filePath: 'README.md',
      lineNumber: 10,
      startLine: 8,
      endLine: 12,
      side: 'left',
      author: 'me',
      isAgent: false,
      body: 'note',
    })
    expect(thread).toMatchObject({ id: 't9', side: 'old' })
  })

  it.each([
    [
      'an input object',
      { author: 'me', isAgent: false, body: 'b' },
      { author: 'me', isAgent: false, body: 'b' },
    ],
    ['a plain string', 'plain', { body: 'plain' }],
  ])('replyToThread accepts %s', async (_name, input, sent) => {
    requestMock.mockResolvedValueOnce(wireThread())

    await replyToThread('ws-4', 't 9', input)

    expect(requestMock).toHaveBeenCalledWith('git.review-reply', {
      workspace: 'ws-4',
      thread: 't 9',
      ...sent,
    })
  })

  it.each([true, false])(
    'setThreadResolved sends resolved=%s and maps the answer',
    async (resolved) => {
      requestMock.mockResolvedValueOnce(wireThread({ status: resolved ? 'resolved' : 'open' }))

      const thread = await setThreadResolved('ws-6', 'thread-abc', resolved)

      expect(requestMock).toHaveBeenCalledWith('git.review-resolve', {
        workspace: 'ws-6',
        thread: 'thread-abc',
        resolved,
      })
      expect(thread.isResolved).toBe(resolved)
    },
  )

  it('deleteThread asks git.review-delete-thread', async () => {
    requestMock.mockResolvedValueOnce(null)

    await deleteThread('ws-6', 'thread-abc')

    expect(requestMock).toHaveBeenCalledWith('git.review-delete-thread', {
      workspace: 'ws-6',
      thread: 'thread-abc',
    })
  })

  it('deleteMessage asks git.review-delete-message and returns the mapped thread', async () => {
    requestMock.mockResolvedValueOnce(wireThread({ id: 't9' }))

    const thread = await deleteMessage('ws-6', 't9', 'm2')

    expect(requestMock).toHaveBeenCalledWith('git.review-delete-message', {
      workspace: 'ws-6',
      thread: 't9',
      message: 'm2',
    })
    expect(thread.id).toBe('t9')
  })

  it('editMessage asks git.review-edit-message with the new body', async () => {
    requestMock.mockResolvedValueOnce(
      wireThread({ messages: [{ id: 'm1', isAgent: false, body: 'edited', createdAt: 'c' }] }),
    )

    const thread = await editMessage('ws-6', 't9', 'm1', 'edited')

    expect(requestMock).toHaveBeenCalledWith('git.review-edit-message', {
      workspace: 'ws-6',
      thread: 't9',
      message: 'm1',
      body: 'edited',
    })
    expect(thread.messages[0].body).toBe('edited')
  })

  it('lets a refused action reject to the caller', async () => {
    requestMock.mockRejectedValueOnce(new Error('refused'))

    await expect(deleteThread('ws-6', 't')).rejects.toThrow('refused')
  })
})
