import { events, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ReviewConversationView } from '@/review/thread/conversation/review-conversation-view'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))
vi.mock('@/review/thread/conversation/review-thread-snippet', () => ({
  ReviewThreadSnippet: () => null,
}))

const requestMock = vi.mocked(request)

const ME = { login: 'ada', displayName: 'Ada', avatarUrl: '' }

function wireThread(id: string, filePath: string, status: 'open' | 'resolved') {
  return {
    id,
    filePath,
    lineNumber: filePath ? 4 : 0,
    startLine: 0,
    endLine: 0,
    side: 'right',
    status,
    createdAt: 'c',
    messages: [
      { id: `${id}-m`, author: 'ada', isAgent: false, body: `body of ${id}`, createdAt: 'c' },
    ],
  }
}

function serve(threads: object[]) {
  requestMock.mockImplementation(async (action: string) => {
    if (action === 'git.review-list') return threads
    if (action === 'git.identity') return ME
    return null
  })
}

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(events.on).mockReturnValue(vi.fn())
})

describe('ReviewConversationView', () => {
  it('lists a file thread and a general one and offers to comment on the branch itself', async () => {
    serve([wireThread('t1', 'a.ts', 'open'), wireThread('t2', '', 'open')])

    render(<ReviewConversationView wsId="ws-conversation-1" onJumpToLine={vi.fn()} />)

    expect(await screen.findByText('body of t1')).toBeTruthy()
    expect(screen.getByText('body of t2')).toBeTruthy()
    expect(screen.getByRole('textbox', { name: 'Leave a comment' })).toBeTruthy()
  })

  it.each(['open', 'resolved'] as const)(
    'jumps to the line of a %s file thread',
    async (status) => {
      serve([wireThread('t1', 'a.ts', status)])
      const onJumpToLine = vi.fn()
      render(<ReviewConversationView wsId="ws-conversation-2" onJumpToLine={onJumpToLine} />)

      fireEvent.click(await screen.findByRole('button', { name: 'Jump to line' }))

      expect(onJumpToLine).toHaveBeenCalledWith(
        expect.objectContaining({ id: 't1', filePath: 'a.ts' }),
      )
    },
  )

  it('posts a general comment', async () => {
    serve([])
    render(<ReviewConversationView wsId="ws-conversation-3" onJumpToLine={vi.fn()} />)

    fireEvent.change(screen.getByRole('textbox', { name: 'Leave a comment' }), {
      target: { value: 'overall fine' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Comment' }))

    await waitFor(() =>
      expect(requestMock).toHaveBeenCalledWith(
        'git.review-post',
        expect.objectContaining({ workspace: 'ws-conversation-3', body: 'overall fine' }),
      ),
    )
  })
})
