import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { useFilteredFileTree } from '@/features/file-explorer/file-explorer/hooks/use-filtered-file-tree'
import type { FileEntry } from '@/features/file-system/types/app'
import { useSettingsStore } from '@/features/settings/store'

const files: FileEntry[] = [
  {
    name: 'src',
    path: '/r/src',
    isDir: true,
    children: [{ name: 'a.ts', path: '/r/src/a.ts', isDir: false }],
  },
  { name: 'notes.log', path: '/r/notes.log', isDir: false },
  { name: '.env', path: '/r/.env', isDir: false },
]

const configure = (settings: object) =>
  useSettingsStore.setState((state) => ({ settings: { ...state.settings, ...settings } }))

const filter = () =>
  renderHook(() => useFilteredFileTree({ workspaceId: null, files, rootFolderPath: '/r' })).result
    .current

beforeEach(() => {
  configure({
    hiddenFilePatterns: [],
    hiddenDirectoryPatterns: [],
    showHiddenFilesInFileTree: true,
    showGitignoredFilesInFileTree: true,
  })
})

describe('useFilteredFileTree', () => {
  it.each([
    {
      name: 'every entry when nothing is hidden',
      settings: {},
      names: ['src', 'notes.log', '.env'],
    },
    {
      name: 'dotfiles out when hidden files are off',
      settings: { showHiddenFilesInFileTree: false },
      names: ['src', 'notes.log'],
    },
    {
      name: 'entries matching a hidden file pattern out',
      settings: { hiddenFilePatterns: ['*.log'] },
      names: ['src', '.env'],
    },
    {
      name: 'a folder matching a hidden directory pattern out',
      settings: { hiddenDirectoryPatterns: ['src'] },
      names: ['notes.log', '.env'],
    },
  ])('keeps $name', ({ settings, names }) => {
    configure(settings)
    expect(filter().filteredFiles.map((file) => file.name)).toEqual(names)
  })

  it('names the workspace root and the top-level folders', () => {
    expect(filter().workspaceRootPaths).toEqual(['/r', '/r/src'])
  })

  it('answers visibility for single paths', () => {
    configure({ showHiddenFilesInFileTree: false, hiddenFilePatterns: ['*.log'] })
    const { isVisible } = filter()
    expect(isVisible('/r/src/a.ts', 'a.ts', false)).toBe(true)
    expect(isVisible('/r/.env', '.env', false)).toBe(false)
    expect(isVisible('/r/notes.log', 'notes.log', false)).toBe(false)
  })
})
