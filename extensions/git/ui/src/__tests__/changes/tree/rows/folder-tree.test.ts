import { describe, expect, it } from 'vitest'
import { buildFolderTree } from '@/changes/tree/rows/folder-tree'
import type { ChangedFile } from '@/changes/tree/model/changed-file'
import type { FolderNode } from '@/changes/tree/model/folder-node'

function file(path: string): ChangedFile {
  return { path, status: 'modified', added: 1, deleted: 0, signature: 's' }
}

function outline(node: FolderNode): string[] {
  const folders = [...node.folders.values()].flatMap((child) =>
    outline(child).map((line) => `${child.name}/${line}`),
  )
  return [...node.files.map((entry) => entry.label), ...folders]
}

const CASES: [string, string[], string[]][] = [
  ['nested paths', ['src/a.ts', 'src/b/c.ts', 'd.ts'], ['d.ts', 'src/a.ts', 'src/b/c.ts']],
  ['an untracked folder keeps its whole path as the label', ['src/utils/'], ['src/src/utils/']],
  ['backslashes separate folders', ['src\\a.ts'], ['src/a.ts']],
  ['empty paths are dropped', ['', '/'], []],
]

describe('buildFolderTree', () => {
  it.each(CASES)('%s', (_name, paths, expected) => {
    expect(outline(buildFolderTree(paths.map(file)))).toEqual(expected)
  })

  it('gives each folder its full path', () => {
    const root = buildFolderTree([file('a/b/c.ts')])
    expect(root.folders.get('a')?.folders.get('b')?.path).toBe('a/b')
  })
})
