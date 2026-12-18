import type { ChangedFile } from '@/changes/tree/model/changed-file'
import type { FolderNode } from '@/changes/tree/model/folder-node'

const SEPARATORS = /[/\\]/
const TRAILING_SEPARATOR = /[/\\]\s*$/

function segmentsOf(path: string): string[] {
  return path
    .split(SEPARATORS)
    .map((segment) => segment.trim())
    .filter((segment) => segment !== '')
}

function labelOf(path: string, name: string): string {
  return TRAILING_SEPARATOR.test(path) ? path : name
}

function emptyNode(name: string, path: string): FolderNode {
  return { name, path, folders: new Map(), files: [] }
}

function childOf(parent: FolderNode, name: string): FolderNode {
  const existing = parent.folders.get(name)
  if (existing) return existing
  const path = parent.path === '' ? name : `${parent.path}/${name}`
  const created = emptyNode(name, path)
  parent.folders.set(name, created)
  return created
}

function insert(root: FolderNode, file: ChangedFile): void {
  const segments = segmentsOf(file.path)
  const name = segments.pop()
  if (name === undefined) return
  const parent = segments.reduce(childOf, root)
  parent.files.push({ label: labelOf(file.path, name), file })
}

export function buildFolderTree(files: readonly ChangedFile[]): FolderNode {
  const root = emptyNode('', '')
  files.forEach((file) => insert(root, file))
  return root
}
