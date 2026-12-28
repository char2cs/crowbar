import type { ChangedFolder } from './changed-folder'
import type { FolderNode } from './folder-node'

function byText(left: string, right: string): number {
  if (left === right) return 0
  return left < right ? -1 : 1
}

function sortedBy<T>(items: Iterable<T>, textOf: (item: T) => string): T[] {
  return Array.from(items, (item) => ({ item, text: textOf(item).toLowerCase() }))
    .sort((left, right) => byText(left.text, right.text))
    .map(({ item }) => item)
}

function chainOf(start: FolderNode): { label: string; end: FolderNode } {
  const names = [start.name]
  let end = start
  while (end.files.length === 0 && end.folders.size === 1) {
    end = [...end.folders.values()][0]
    names.push(end.name)
  }
  return { label: names.join('/'), end }
}

function arrangeLevel(node: FolderNode, label: string): ChangedFolder {
  const folders = sortedBy(node.folders.values(), (folder) => folder.name).map((folder) => {
    const chain = chainOf(folder)
    return arrangeLevel(chain.end, chain.label)
  })
  const files = sortedBy(node.files, (entry) => entry.file.path)
  const total = folders.reduce((sum, folder) => sum + folder.total, files.length)
  return { path: node.path, label, folders, files, total }
}

export function arrangeFolder(root: FolderNode): ChangedFolder {
  return arrangeLevel(root, root.name)
}
