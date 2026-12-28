import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { ChangedFiles } from '@/changes/panel/changed-files'
import type { FollowedListing } from '@/listing/feed/followed-listing'
import { useViewedMarks } from '@/viewed/feed/use-viewed-marks'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), open: vi.fn(), events: { on: vi.fn() } }))
vi.mock('@/viewed/feed/use-viewed-marks', () => ({ useViewedMarks: vi.fn() }))

const refreshFiles = vi.fn()

const refreshMarks = vi.fn()

const LISTING: FollowedListing = {
  files: [listed('a.ts')],
  loaded: true,
  complete: true,
  failed: false,
  refresh: refreshFiles,
}

function show(over: Partial<FollowedListing>, { marksFailed = false } = {}) {
  const marks = { marks: new Map(), failed: marksFailed, change: vi.fn(), refresh: refreshMarks }
  vi.mocked(useViewedMarks).mockReturnValue(marks)
  render(
    <ChangedFiles folderId="f1" listing={{ ...LISTING, ...over }} threads={{}} compact={false} />,
  )
}

beforeEach(() => vi.clearAllMocks())

describe('ChangedFiles', () => {
  it.each([
    { name: 'one file', over: {}, said: 'Changed — 1 file' },
    { name: 'no file', over: { files: [] }, said: 'Changed — 0 files' },
    { name: 'files still to come', over: { complete: false }, said: 'Changed — 1+ files' },
    { name: 'a list not read yet', over: { loaded: false }, said: undefined },
  ])('counts $name', ({ over, said }) => {
    show(over)
    expect(screen.queryByText(/^Changed/)?.textContent).toBe(said)
  })

  it.each([
    { name: 'files', failed: true, marksFailed: false, retried: refreshFiles },
    { name: 'viewed marks', failed: false, marksFailed: true, retried: refreshMarks },
  ])('reads the $name again when asked', ({ failed, marksFailed, retried }) => {
    show({ failed }, { marksFailed })
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(retried).toHaveBeenCalledTimes(1)
  })
})
