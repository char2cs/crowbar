import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { arrangeFolder } from '@/changes/tree/folder/arrange-folder'
import type { ChangedFolder } from '@/changes/tree/folder/changed-folder'
import { buildFolderTree } from '@/changes/tree/folder/folder-tree'

function outline({ folders, files }: ChangedFolder): string[] {
  const below = folders.flatMap((folder) => [
    `${folder.label} (${folder.total})`,
    ...outline(folder),
  ])
  return [...below, ...files.map((entry) => entry.label)]
}

describe('arrangeFolder', () => {
  it.each([
    {
      name: 'puts folders first and sorts without regard to case',
      paths: ['b.ts', 'A.ts', 'z/x.ts', 'B/x.ts'],
      shown: ['B (1)', 'x.ts', 'z (1)', 'x.ts', 'A.ts', 'b.ts'],
    },
    {
      name: 'joins folders that hold only one folder',
      paths: ['a/b/c/one.ts', 'a/b/c/two.ts'],
      shown: ['a/b/c (2)', 'one.ts', 'two.ts'],
    },
    {
      name: 'counts every file below a folder',
      paths: ['a/one.ts', 'a/b/two.ts'],
      shown: ['a (2)', 'b (1)', 'two.ts', 'one.ts'],
    },
  ])('$name', ({ paths, shown }) => {
    const root = arrangeFolder(buildFolderTree(paths.map((path) => listed(path))))
    expect(outline(root)).toEqual(shown)
    expect(root.total).toBe(paths.length)
  })
})
