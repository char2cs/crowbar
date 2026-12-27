import { events, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { BranchReviewPane } from '@/review/pane/branch-review-pane'
import type { UseReviewFilesSummaryResult as Summary } from '@/review/file/summary/use-review-files-summary-result'
import type { ReviewThread } from '@/review/thread/review-thread'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const THREAD: ReviewThread = {
  id: 't1',
  filePath: 'a.ts',
  lineNumber: 8,
  startLine: 8,
  endLine: 8,
  side: 'new',
  messages: [],
  isResolved: false,
}

vi.mock('@/review/thread/conversation/review-conversation-view', () => ({
  ReviewConversationView: (props: { onJumpToLine(thread: ReviewThread): void }) => (
    <button onClick={() => props.onJumpToLine(THREAD)}>jump</button>
  ),
}))

vi.mock('@/review/tab/review-diff-tab', () => ({
  ReviewDiffTab: (props: { lineRequest?: object; diffStyle: string; summary: Summary }) => (
    <div>
      <div data-testid="diff-tab">{`${props.diffStyle} ${JSON.stringify(props.lineRequest ?? null)}`}</div>
      <button onClick={props.summary.reload}>{props.summary.files.length} files, read again</button>
    </div>
  ),
}))

const requestMock = vi.mocked(request)

const FILES = [
  {
    path: 'a.ts',
    status: 'modified',
    additions: 5,
    deletions: 2,
    uncommitted: false,
    staged: false,
  },
  { path: 'b.ts', status: 'added', additions: 3, deletions: 0, uncommitted: false, staged: false },
]

function renderPane(view: 'conversation' | 'files') {
  const onViewChange = vi.fn()
  const props = {
    wsId: 'ws-1',
    onViewChange,
    diffStyle: 'unified' as const,
    onDiffStyleChange: vi.fn(),
  }
  const view_ = render(<BranchReviewPane {...props} view={view} />)
  return {
    onViewChange,
    show: (next: 'conversation' | 'files') =>
      view_.rerender(<BranchReviewPane {...props} view={next} />),
  }
}

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(events.on).mockReturnValue(vi.fn())
  requestMock.mockImplementation(async (action: string, args) => {
    if (action === 'git.review-list')
      return [{ ...THREAD, side: 'right', status: 'open', messages: [] }]
    if (action === 'git.status') return { title: '', branch: 'feature/tax', parent: 'main' }
    return (args as { view?: string }).view === 'files' ? FILES : []
  })
})

describe('BranchReviewPane', () => {
  it('titles the review with its branch and the size of the change, and counts both tabs', async () => {
    renderPane('conversation')

    expect(await screen.findByRole('heading', { name: 'feature/tax' })).toBeTruthy()
    expect(await screen.findByText('2 files')).toBeTruthy()
    expect(screen.getByText('+8')).toBeTruthy()
    expect(screen.getByText('-2')).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'Conversation1' })).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'Files changed2' })).toBeTruthy()
  })

  it.each([
    { view: 'conversation', tab: 'Files changed2', next: 'files' },
    { view: 'files', tab: 'Conversation1', next: 'conversation' },
  ] as const)('asks for the $next view from the $view view', async ({ view, tab, next }) => {
    const { onViewChange } = renderPane(view)

    fireEvent.click(await screen.findByRole('tab', { name: tab }))

    expect(onViewChange).toHaveBeenCalledWith(next)
  })

  it('shows the diff on the line of a thread chosen in the conversation', async () => {
    const { onViewChange, show } = renderPane('conversation')

    fireEvent.click(screen.getByRole('button', { name: 'jump' }))
    show('files')

    expect(onViewChange).toHaveBeenCalledWith('files')
    expect(screen.getByTestId('diff-tab').textContent).toBe(
      'unified {"path":"a.ts","lineNumber":8,"side":"new","nonce":1}',
    )
  })

  it('reads the changed files once for the title, the tabs and the diff', async () => {
    const reads = () =>
      requestMock.mock.calls.filter(([, args]) => (args as { view?: string }).view === 'files')
    renderPane('files')

    fireEvent.click(await screen.findByRole('button', { name: '2 files, read again' }))
    await screen.findByRole('button', { name: '2 files, read again' })

    expect(reads()).toHaveLength(2)
  })
})
