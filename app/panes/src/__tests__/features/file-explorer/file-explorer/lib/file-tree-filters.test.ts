import { describe, expect, it } from 'vitest'
import {
  buildUserIgnore,
  collectWorkspaceRoots,
  filterFileTree,
  isUserHiddenPath,
} from '@/features/file-explorer/file-explorer/lib/file-tree-filters'
import type { FileEntry } from '@/features/file-system/types/app'

describe('collectWorkspaceRoots', () => {
  it.each([
    { name: 'the top-level folders', files: ['a', 'b'], root: undefined, roots: ['a', 'b'] },
    { name: 'a root folder put first', files: ['a'], root: '/r', roots: ['/r', 'a'] },
    {
      name: 'a root folder already listed once',
      files: ['/r', 'a'],
      root: '/r',
      roots: ['/r', 'a'],
    },
  ])('collects $name', ({ files, root, roots }) => {
    const entries: FileEntry[] = files.map((path) => ({ name: path, path, isDir: true }))
    expect(collectWorkspaceRoots(entries, root)).toEqual(roots)
  })

  it('ignores plain files', () => {
    expect(collectWorkspaceRoots([{ name: 'f', path: 'f', isDir: false }])).toEqual([])
  })
})

describe('isUserHiddenPath', () => {
  const userIgnore = buildUserIgnore(['*.log'], ['dist'])
  it.each([
    { name: 'a file matching a file pattern', path: '/r/x.log', isDir: false, hidden: true },
    { name: 'a folder matching a folder pattern', path: '/r/dist', isDir: true, hidden: true },
    { name: 'a file inside a hidden folder', path: '/r/dist/a.ts', isDir: false, hidden: true },
    { name: 'a plain file', path: '/r/a.ts', isDir: false, hidden: false },
    { name: 'a file named like a folder pattern', path: '/r/dist', isDir: false, hidden: false },
    { name: 'the root itself', path: '/r', isDir: true, hidden: false },
  ])('judges $name', ({ path, isDir, hidden }) => {
    expect(isUserHiddenPath({ userIgnore, root: '/r', path, isDir })).toBe(hidden)
  })

  it('hides nothing outside a workspace root', () => {
    expect(isUserHiddenPath({ userIgnore, root: undefined, path: '/o/x.log', isDir: false })).toBe(
      false,
    )
  })
})

describe('filterFileTree', () => {
  const files: FileEntry[] = [
    { name: '.DS_Store', path: '/r/.DS_Store', isDir: false },
    { name: '.env', path: '/r/.env', isDir: false },
    { name: 'build', path: '/r/build', isDir: true, children: [{ name: 'o', path: '/r/build/o' }] },
    { name: 'a.ts', path: '/r/a.ts', isDir: false },
    { name: 'x.log', path: '/r/x.log', isDir: false },
  ]
  const rules = {
    isGitIgnored: (path: string) => path.startsWith('/r/build'),
    isUserHidden: (path: string) => path.endsWith('.log'),
    showHidden: false,
    showGitignored: false,
  }
  const names = (entries: FileEntry[]) => entries.map((entry) => entry.name)

  it('drops always-hidden, user-hidden, dotfile and ignored entries by default', () => {
    expect(names(filterFileTree(files, rules))).toEqual(['a.ts'])
  })

  it('keeps hidden and ignored entries when asked, marking the ignored ones', () => {
    const shown = filterFileTree(files, { ...rules, showHidden: true, showGitignored: true })
    expect(names(shown)).toEqual(['.env', 'build', 'a.ts'])
    expect(shown.find((entry) => entry.name === 'build')?.ignored).toBe(true)
    expect(shown.find((entry) => entry.name === 'build')?.children).toHaveLength(1)
  })
})
