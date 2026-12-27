import { arrangeFolder } from '@/changes/tree/folder/arrange-folder'
import { buildFolderTree } from '@/changes/tree/folder/folder-tree'
import { listed } from './listed'

export const FILES = ['src/deep/a.ts', 'src/deep/b.ts', 'src/c.ts', 'd.ts'].map((path) =>
  listed(path),
)

export const ROOT = arrangeFolder(buildFolderTree(FILES))
