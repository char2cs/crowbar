import { request } from '@crowbar/pane-sdk'
import { render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ReviewThreadSnippet } from '@/review/thread/conversation/review-thread-snippet'
import type { ReviewThread } from '@/review/thread/model/review-thread'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))
vi.mock('@pierre/diffs/react', async () => {
  const { createElement } = await import('react')
  return {
    PatchDiff: (props: { patch: string; selectedLines: unknown }) =>
      createElement(
        'pre',
        { 'data-testid': 'patch', 'data-selected': JSON.stringify(props.selectedLines) },
        props.patch,
      ),
  }
})

const requestMock = vi.mocked(request)

const PATCH = [
  'diff --git a/a.ts b/a.ts',
  '--- a/a.ts',
  '+++ b/a.ts',
  '@@ -1,3 +1,3 @@',
  ' one',
  '-two',
  '+TWO',
  ' three',
  '',
].join('\n')

function thread(overrides: Partial<ReviewThread>): ReviewThread {
  return {
    id: 't1',
    filePath: 'a.ts',
    lineNumber: 2,
    startLine: 2,
    endLine: 2,
    side: 'new',
    messages: [],
    isResolved: false,
    ...overrides,
  }
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('ReviewThreadSnippet', () => {
  it('shows the lines the thread is about', async () => {
    requestMock.mockResolvedValue({ text: PATCH, lines: 7, truncated: false })

    render(<ReviewThreadSnippet wsId="ws-1" thread={thread({})} />)

    const shown = await screen.findByTestId('patch')
    expect(shown.textContent).toContain('+TWO')
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      view: 'patch',
      path: 'a.ts',
    })
  })

  it.each([
    { side: 'new', selected: 'additions' },
    { side: 'old', selected: 'deletions' },
  ] as const)(
    'selects the $selected side for a comment on the $side file',
    async ({ side, selected }) => {
      requestMock.mockResolvedValue({ text: PATCH, lines: 7, truncated: false })

      render(<ReviewThreadSnippet wsId="ws-1" thread={thread({ side })} />)

      const shown = await screen.findByTestId('patch')
      expect(JSON.parse(shown.dataset.selected ?? '')).toEqual({ start: 2, end: 2, side: selected })
    },
  )

  it('says the lines could not be loaded when the patch fails', async () => {
    requestMock.mockRejectedValue(new Error('offline'))

    render(<ReviewThreadSnippet wsId="ws-1" thread={thread({})} />)

    await waitFor(() => expect(screen.getByText('Couldn’t load these lines.')).toBeTruthy())
  })

  it('shows nothing when the line is no longer part of the patch', async () => {
    requestMock.mockResolvedValue({ text: PATCH, lines: 7, truncated: false })

    const { container } = render(
      <ReviewThreadSnippet wsId="ws-1" thread={thread({ lineNumber: 99, startLine: 99 })} />,
    )

    await waitFor(() => expect(requestMock).toHaveBeenCalled())
    expect(container.textContent).toBe('')
  })
})
