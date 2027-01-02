import { events, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { useEffect } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { pointer } from '@/__tests__/__fixtures__/phone/pointer'
import { listed } from '@/__tests__/__fixtures__/listed'
import type { FollowedListing } from '@/listing/feed/followed-listing'
import type { ReviewCodeViewHandle } from '@/review/code/review-code-view-handle'
import { ReviewDiffTab } from '@/review/tab/review-diff-tab'
import type { SearchHit } from '@/review/search/search-hit'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const surface: ReviewCodeViewHandle = { revealFile: vi.fn(), revealLine: vi.fn() }
const HIT: SearchHit = { path: 'a.ts', side: 'new', lineNumber: 5, preview: 'x' }

vi.mock('@/review/code/review-code-view', () => ({
  ReviewCodeView: (props: {
    files: readonly unknown[]
    diffStyle: string
    surfaceRef(handle: ReviewCodeViewHandle): void
  }) => {
    useEffect(() => props.surfaceRef(surface), [props])
    return (
      <div data-testid="code-view" data-layout={props.diffStyle}>
        {props.files.length} files
      </div>
    )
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

function listingOf(overrides: Partial<FollowedListing> = {}) {
  const read = { files: [], loaded: true, complete: true, failed: false }
  return { ...read, refresh: vi.fn(), ...overrides }
}

function renderTab(overrides: Partial<Parameters<typeof ReviewDiffTab>[0]> = {}) {
  const props = {
    listing: listingOf(),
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

const ONE_FILE = listed('a.ts')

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
    renderTab({ commit, listing: listingOf({ loaded: false, complete: false }) })

    expect(screen.getByRole('status').textContent).toBe(label)
  })

  it.each([
    {
      state: 'has no changes',
      listing: listingOf(),
      said: 'No changes between this branch and its parent.',
      action: 'Refresh',
    },
    {
      state: 'could not be read',
      listing: listingOf({ loaded: false, complete: false, failed: true }),
      said: 'Could not load the changes on this branch.',
      action: 'Try again',
    },
  ])('offers to read again when the branch $state', ({ listing, said, action }) => {
    renderTab({ listing })

    fireEvent.click(screen.getByRole('button', { name: action }))

    expect(screen.getByText(said)).toBeTruthy()
    expect(listing.refresh).toHaveBeenCalledTimes(1)
  })

  it.each([
    { complete: true, said: 'Could not update the list of changed files.' },
    { complete: false, said: 'Could not load all changed files.' },
  ])('keeps the files on screen when a later read failed: $said', async ({ complete, said }) => {
    const listing = listingOf({ files: [ONE_FILE], complete, failed: true })
    renderTab({ listing })

    expect((await screen.findByTestId('code-view')).textContent).toBe('1 files')
    expect(screen.getByRole('alert').textContent).toContain(said)
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(listing.refresh).toHaveBeenCalledTimes(1)
  })

  it('shows the first files while the others are still loading', async () => {
    renderTab({ listing: listingOf({ files: [ONE_FILE], complete: false }) })

    expect((await screen.findByTestId('code-view')).textContent).toBe('1 files')
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it.each([
    { place: 'a phone', narrow: true, layout: 'unified' },
    { place: 'a wide page', narrow: false, layout: 'split' },
  ])('draws side by side as $layout on $place', async ({ narrow, layout }) => {
    pointer(narrow)
    renderTab({ listing: listingOf({ files: [ONE_FILE] }) })

    expect((await screen.findByTestId('code-view')).dataset.layout).toBe(layout)
    vi.restoreAllMocks()
  })

  it('shows the changed files and reveals a search hit in the code view', async () => {
    const host = document.body.appendChild(document.createElement('div'))
    const listing = listingOf({ files: [ONE_FILE] })
    const { onDiffStyleChange } = renderTab({ toolbarHost: host, listing })
    expect((await screen.findByTestId('code-view')).textContent).toBe('1 files')

    fireEvent.click(screen.getByRole('button', { name: 'Inline diff' }))
    fireEvent.click(screen.getByRole('button', { name: 'Find in diff' }))
    fireEvent.click(await screen.findByRole('button', { name: 'pick hit' }))

    expect(host.contains(screen.getByRole('button', { name: 'Find in diff' }))).toBe(true)
    expect(onDiffStyleChange).toHaveBeenCalledWith('unified')
    await waitFor(() => expect(surface.revealLine).toHaveBeenCalledWith('a.ts', 5, 'new'))
  })

  it('opens the search with Ctrl+F and closes it again', async () => {
    renderTab({ listing: listingOf({ files: [ONE_FILE] }) })
    const code = await screen.findByTestId('code-view')

    fireEvent.keyDown(code, { key: 'f', ctrlKey: true })
    fireEvent.click(await screen.findByRole('button', { name: 'close bar' }))

    expect(screen.queryByRole('button', { name: 'close bar' })).toBeNull()
  })
})
