import { events, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { useEffect } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ReviewCodeViewHandle } from '@/review/code/review-code-view-handle'
import type { GitDiff } from '@/review/file/git-diff'
import type { UseReviewFilesSummaryResult } from '@/review/file/summary/use-review-files-summary-result'
import { ReviewDiffTab } from '@/review/tab/review-diff-tab'
import type { SearchHit } from '@/review/search/search-hit'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const surface: ReviewCodeViewHandle = { revealFile: vi.fn(), revealLine: vi.fn() }
const HIT: SearchHit = { path: 'a.ts', side: 'new', lineNumber: 5, preview: 'x' }

vi.mock('@/review/code/review-code-view', () => ({
  ReviewCodeView: (props: {
    files: readonly unknown[]
    surfaceRef(handle: ReviewCodeViewHandle): void
  }) => {
    useEffect(() => props.surfaceRef(surface), [props])
    return <div data-testid="code-view">{props.files.length} files</div>
  },
}))

vi.mock('@/review/search/bar/review-search-bar', () => ({
  ReviewSearchBar: (props: { onSelectHit(hit: SearchHit): void; onClose(): void }) => (
    <div>
      <button onClick={() => props.onSelectHit(HIT)}>pick hit</button>
      <button onClick={props.onClose}>close bar</button>
    </div>
  ),
}))

const requestMock = vi.mocked(request)

function summaryOf(overrides: Partial<UseReviewFilesSummaryResult> = {}) {
  return { files: [], loaded: true, failed: false, reload: vi.fn(), ...overrides }
}

function renderTab(overrides: Partial<Parameters<typeof ReviewDiffTab>[0]> = {}) {
  const props = {
    summary: summaryOf(),
    wsId: 'ws-1',
    diffStyle: 'split' as const,
    onDiffStyleChange: vi.fn(),
    scrollMemory: {} as never,
    toolbarHost: null,
    ...overrides,
  }
  render(<ReviewDiffTab {...props} />)
  return props
}

const ONE_FILE = { file_path: 'a.ts', additions: 1, deletions: 0 } as GitDiff

beforeEach(() => {
  requestMock.mockReset()
  requestMock.mockResolvedValue([])
  vi.mocked(events.on).mockReturnValue(vi.fn())
  vi.mocked(surface.revealLine).mockReset()
})

describe('ReviewDiffTab', () => {
  it.each([
    { commit: undefined, label: 'Loading branch diff' },
    { commit: 'abc', label: 'Loading commit diff' },
  ])('says "$label" until the files are known', ({ commit, label }) => {
    renderTab({ commit, summary: summaryOf({ loaded: false }) })

    expect(screen.getByRole('status').textContent).toBe(label)
  })

  it.each([
    {
      state: 'has no changes',
      summary: summaryOf(),
      said: 'No changes between this branch and its parent.',
      action: 'Refresh',
    },
    {
      state: 'could not be read',
      summary: summaryOf({ loaded: false, failed: true }),
      said: 'Could not load the changes on this branch.',
      action: 'Try again',
    },
  ])('offers to read again when the branch $state', ({ summary, said, action }) => {
    renderTab({ summary })

    fireEvent.click(screen.getByRole('button', { name: action }))

    expect(screen.getByText(said)).toBeTruthy()
    expect(summary.reload).toHaveBeenCalledTimes(1)
  })

  it('keeps the files on screen when only a later read failed', async () => {
    renderTab({ summary: summaryOf({ files: [ONE_FILE], failed: true }) })

    expect((await screen.findByTestId('code-view')).textContent).toBe('1 files')
  })

  it('shows the changed files and reveals a search hit in the code view', async () => {
    const host = document.body.appendChild(document.createElement('div'))
    const summary = summaryOf({ files: [ONE_FILE] })
    const { onDiffStyleChange } = renderTab({ toolbarHost: host, summary })
    expect((await screen.findByTestId('code-view')).textContent).toBe('1 files')

    fireEvent.click(screen.getByRole('button', { name: 'Inline diff' }))
    fireEvent.click(screen.getByRole('button', { name: 'Find in diff' }))
    fireEvent.click(await screen.findByRole('button', { name: 'pick hit' }))

    expect(host.contains(screen.getByRole('button', { name: 'Find in diff' }))).toBe(true)
    expect(onDiffStyleChange).toHaveBeenCalledWith('unified')
    await waitFor(() => expect(surface.revealLine).toHaveBeenCalledWith('a.ts', 5, 'new'))
  })

  it('opens the search with Ctrl+F and closes it again', async () => {
    renderTab({ summary: summaryOf({ files: [ONE_FILE] }) })
    const code = await screen.findByTestId('code-view')

    fireEvent.keyDown(code, { key: 'f', ctrlKey: true })
    fireEvent.click(await screen.findByRole('button', { name: 'close bar' }))

    expect(screen.queryByRole('button', { name: 'close bar' })).toBeNull()
  })
})
