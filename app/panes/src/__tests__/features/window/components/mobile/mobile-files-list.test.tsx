import { render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { MobileFilesList } from '@/features/window/components/mobile/mobile-files-list'
import type { NativeFiles } from '@/features/window/native-chrome/types/screen/native-files'

const snapshot: NativeFiles = {
  header: null,
  loading: false,
  compactFolders: false,
  activePath: null,
  expanded: [],
  files: [
    { name: 'docs', path: '/r/docs', isDir: true, children: [] },
    { name: 'README.md', path: '/r/README.md', isDir: false },
  ],
}

beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(402)
  vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockReturnValue(800)
})
afterEach(() => vi.restoreAllMocks())

describe('MobileFilesList', () => {
  it('lists the tree’s rows', () => {
    render(<MobileFilesList snapshot={snapshot} query="" />)
    expect(screen.getAllByRole('treeitem').map((row) => row.textContent)).toEqual([
      'docs',
      'README.md',
    ])
  })

  it.each([
    { name: 'says it is loading', files: [], loading: true, query: '', text: 'Loading files…' },
    { name: 'says it has no files', files: [], loading: false, query: '', text: 'No files' },
    {
      name: 'says nothing matches the search',
      files: snapshot.files,
      loading: false,
      query: ' zzz ',
      text: 'No files match “zzz”',
    },
  ])('$name', ({ files, loading, query, text }) => {
    render(<MobileFilesList snapshot={{ ...snapshot, files, loading }} query={query} />)
    expect(screen.getByText(text)).toBeVisible()
    expect(screen.queryByRole('tree')).toBeNull()
  })
})
