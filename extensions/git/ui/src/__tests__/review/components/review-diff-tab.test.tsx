import { events, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { useEffect } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ReviewCodeViewHandle } from '@/review/components/diff/review-code-view-handle'
import { ReviewDiffTab } from '@/review/components/review-diff-tab'
import type { SearchHit } from '@/review/types/search-hit'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const surface: ReviewCodeViewHandle = { revealFile: vi.fn(), revealLine: vi.fn() }
const HIT: SearchHit = { path: 'a.ts', side: 'new', lineNumber: 5, preview: 'x' }

vi.mock('@/review/components/diff/review-code-view', () => ({
  ReviewCodeView: (props: {
    files: readonly unknown[]
    surfaceRef(handle: ReviewCodeViewHandle): void
  }) => {
    useEffect(() => props.surfaceRef(surface), [props])
    return <div data-testid="code-view">{props.files.length} files</div>
  },
}))

vi.mock('@/review/components/diff/review-search-bar', () => ({
  ReviewSearchBar: (props: { onSelectHit(hit: SearchHit): void; onClose(): void }) => (
    <div>
      <button onClick={() => props.onSelectHit(HIT)}>pick hit</button>
      <button onClick={props.onClose}>close bar</button>
    </div>
  ),
}))

const requestMock = vi.mocked(request)

function serve(files: object[]) {
  requestMock.mockImplementation(async (_action, args) => {
    const view = (args as { view?: string }).view
    if (view === 'files') return files
    return []
  })
}

function renderTab(overrides: Partial<Parameters<typeof ReviewDiffTab>[0]> = {}) {
  const props = {
    onRetry: vi.fn(),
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

const ONE_FILE = [
  {
    path: 'a.ts',
    status: 'modified',
    additions: 1,
    deletions: 0,
    uncommitted: false,
    staged: false,
  },
]

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(events.on).mockReturnValue(vi.fn())
  vi.mocked(surface.revealLine).mockReset()
})

describe('ReviewDiffTab', () => {
  it.each([
    { commit: undefined, label: 'Loading branch diff' },
    { commit: 'abc', label: 'Loading commit diff' },
  ])('says "$label" until the files are known', ({ commit, label }) => {
    requestMock.mockReturnValue(new Promise(() => undefined))

    renderTab({ commit })

    expect(screen.getByRole('status').textContent).toBe(label)
  })

  it('offers a refresh when the branch has no changes', async () => {
    serve([])
    const { onRetry } = renderTab()

    fireEvent.click(await screen.findByRole('button', { name: 'Refresh' }))

    expect(screen.getByText('No changes between this branch and its parent.')).toBeTruthy()
    expect(onRetry).toHaveBeenCalledTimes(1)
  })

  it('shows the changed files and reveals a search hit in the code view', async () => {
    serve(ONE_FILE)
    const host = document.body.appendChild(document.createElement('div'))
    const { onDiffStyleChange } = renderTab({ toolbarHost: host })
    expect((await screen.findByTestId('code-view')).textContent).toBe('1 files')

    fireEvent.click(screen.getByRole('button', { name: 'Inline diff' }))
    fireEvent.click(screen.getByRole('button', { name: 'Find in diff' }))
    fireEvent.click(await screen.findByRole('button', { name: 'pick hit' }))

    expect(host.contains(screen.getByRole('button', { name: 'Find in diff' }))).toBe(true)
    expect(onDiffStyleChange).toHaveBeenCalledWith('unified')
    await waitFor(() => expect(surface.revealLine).toHaveBeenCalledWith('a.ts', 5, 'new'))
  })

  it('opens the search with Ctrl+F and closes it again', async () => {
    serve(ONE_FILE)
    renderTab()
    const code = await screen.findByTestId('code-view')

    fireEvent.keyDown(code, { key: 'f', ctrlKey: true })
    fireEvent.click(await screen.findByRole('button', { name: 'close bar' }))

    expect(screen.queryByRole('button', { name: 'close bar' })).toBeNull()
  })
})
