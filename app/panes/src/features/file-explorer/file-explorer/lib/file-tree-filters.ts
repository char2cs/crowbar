import ignore, { type Ignore } from 'ignore'
import type { FileEntry } from '@/features/file-system/types/app'
import { frontendTrace } from '@/utils/frontend-trace'
import { getRelativePath } from '@/utils/path-helpers'
import { isAlwaysHiddenFileName, isHiddenFileTreeName } from './open-all'

interface FileTreeFilterRules {
  isGitIgnored: (path: string, isDir: boolean) => boolean
  isUserHidden: (path: string, isDir: boolean) => boolean
  showHidden: boolean
  showGitignored: boolean
}

interface UserHiddenQuery {
  userIgnore: Ignore
  root: string | undefined
  path: string
  isDir: boolean
}

const withTrailingSlash = (pattern: string) => (pattern.endsWith('/') ? pattern : `${pattern}/`)

const elapsedMs = (startedAt: number) => Math.round((performance.now() - startedAt) * 100) / 100

export function buildUserIgnore(filePatterns: string[], directoryPatterns: string[]): Ignore {
  return ignore().add(filePatterns).add(directoryPatterns.map(withTrailingSlash))
}

export function collectWorkspaceRoots(files: FileEntry[], rootFolderPath?: string): string[] {
  const directories = files.flatMap((file) => (file.isDir ? [file.path] : []))
  if (!rootFolderPath || directories.includes(rootFolderPath)) return directories
  return [rootFolderPath, ...directories]
}

export function isUserHiddenPath({ userIgnore, root, path, isDir }: UserHiddenQuery): boolean {
  if (!root) return false
  const relative = getRelativePath(path, root)
  if (!relative || relative.trim() === '') return false
  return userIgnore.ignores(isDir ? withTrailingSlash(relative) : relative)
}

function filterEntry(item: FileEntry, rules: FileTreeFilterRules): FileEntry[] {
  const isDir = item.isDir ?? false
  const ignored = rules.isGitIgnored(item.path, isDir)
  const hidden =
    isAlwaysHiddenFileName(item.name) ||
    rules.isUserHidden(item.path, isDir) ||
    (!rules.showHidden && isHiddenFileTreeName(item.name)) ||
    (!rules.showGitignored && ignored)
  if (hidden) return []
  const children = item.children && filterFileEntries(item.children, rules)
  return [{ ...item, ignored, children }]
}

function filterFileEntries(items: FileEntry[], rules: FileTreeFilterRules): FileEntry[] {
  return items.flatMap((item) => filterEntry(item, rules))
}

export function filterFileTree(files: FileEntry[], rules: FileTreeFilterRules): FileEntry[] {
  const startedAt = performance.now()
  const filtered = filterFileEntries(files, rules)
  frontendTrace('info', 'file-tree', 'filteredFiles:computed', {
    rootItems: files.length,
    filteredRootItems: filtered.length,
    durationMs: elapsedMs(startedAt),
  })
  return filtered
}
