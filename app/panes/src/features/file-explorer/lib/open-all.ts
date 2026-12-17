import { findFileInTree } from '@/features/file-system/controllers/find-file-in-tree'
import type { DirectoryEntry } from '@/features/file-system/controllers/directory-entry'
import type { FileEntry } from '@/features/file-system/types/file-entry'

export const OPEN_ALL_CONFIRM_THRESHOLD = 100

const ALWAYS_HIDDEN_FILE_NAMES = ['.ds_store']

type ScannedEntry = Pick<DirectoryEntry, 'path' | 'is_dir'>
type EntryVisibility = (path: string, name: string, isDir: boolean) => boolean

interface LocalWalk {
  readDirectory: (path: string) => Promise<ScannedEntry[]>
  isVisible: EntryVisibility
}

export const isAlwaysHiddenFileName = (name: string): boolean =>
  ALWAYS_HIDDEN_FILE_NAMES.includes(name.toLowerCase())

export const isHiddenFileTreeName = (name: string): boolean =>
  name.startsWith('.') && name.length > 1

export const getPathBaseName = (path: string): string => {
  const trimmedPath = path.replace(/[\\/]+$/, '')
  if (!trimmedPath) return path
  const segments = trimmedPath.split(/[\\/]/)
  return segments[segments.length - 1] || path
}

function loadedFilePaths(items: FileEntry[] | undefined): string[] {
  return (items ?? []).flatMap((entry) =>
    entry.isDir ? loadedFilePaths(entry.children) : [entry.path],
  )
}

export function collectLoadedFilesInDirectory(
  tree: FileEntry[],
  directoryPath: string,
  rootFolderPath: string | undefined,
): string[] {
  if (!directoryPath || directoryPath === rootFolderPath) return loadedFilePaths(tree)
  const directory = findFileInTree(tree, directoryPath)
  return directory?.isDir ? loadedFilePaths(directory.children) : []
}

function isVisibleEntry(entry: ScannedEntry, isVisible: EntryVisibility): boolean {
  if (!entry.path) return false
  const name = getPathBaseName(entry.path)
  return !isAlwaysHiddenFileName(name) && isVisible(entry.path, name, entry.is_dir)
}

async function collectPending(
  pending: string[],
  collected: string[],
  walk: LocalWalk,
): Promise<string[]> {
  const currentPath = pending.pop()
  if (currentPath === undefined) return collected

  const entries = currentPath ? await walk.readDirectory(currentPath) : []
  const visible = entries.filter((entry) => isVisibleEntry(entry, walk.isVisible))
  pending.push(...visible.filter((entry) => entry.is_dir).map((entry) => entry.path))
  collected.push(...visible.filter((entry) => !entry.is_dir).map((entry) => entry.path))
  return collectPending(pending, collected, walk)
}

export function collectLocalFilesInDirectory(
  directoryPath: string,
  readDirectory: LocalWalk['readDirectory'],
  isVisible: EntryVisibility,
): Promise<string[]> {
  return collectPending([directoryPath], [], { readDirectory, isVisible })
}
