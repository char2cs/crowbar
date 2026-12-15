import { events, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ReviewConversationView } from '@/review/components/review-conversation-view'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))
vi.mock('@/review/components/review-thread-snippet', () => ({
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
  it.each([
    {
      name: 'a file thread and a general one',
      threads: [wireThread('t1', 'a.ts', 'open'), wireThread('t2', '', 'open')],
      bodies: ['body of t1', 'body of t2'],
    },
    {
      name: 'a lone general thread',
      threads: [wireThread('t2', '', 'open')],
      bodies: ['body of t2'],
    },
  ])('lists $name and offers to comment on the branch itself', async ({ threads, bodies }) => {
    serve(threads)

    render(<ReviewConversationView wsId="ws-conversation-1" onJumpToLine={vi.fn()} />)

    await waitFor(() => expect(screen.getByText(bodies[0])).toBeTruthy())
    bodies.forEach((body) => expect(screen.getByText(body)).toBeTruthy())
    expect(screen.getByRole('textbox', { name: 'Leave a comment' })).toBeTruthy()
  })

  it('jumps to the line of a file thread', async () => {
    serve([wireThread('t1', 'a.ts', 'open')])
    const onJumpToLine = vi.fn()
    render(<ReviewConversationView wsId="ws-conversation-2" onJumpToLine={onJumpToLine} />)

    fireEvent.click(await screen.findByRole('button', { name: 'Jump to line' }))

    expect(onJumpToLine).toHaveBeenCalledWith(
      expect.objectContaining({ id: 't1', filePath: 'a.ts' }),
    )
  })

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
