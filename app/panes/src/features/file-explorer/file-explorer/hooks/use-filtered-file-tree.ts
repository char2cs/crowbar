import { useCallback, useMemo } from 'react'
import { collectGitIgnoreFileReferences } from '@/features/file-explorer/lib/file-tree-gitignore'
import type { FileEntry } from '@/features/file-system/types/app'
import { useSettingsStore } from '@/features/settings/store'
import { pathStartsWithRoot } from '@/utils/path-helpers'
import {
  buildUserIgnore,
  collectWorkspaceRoots,
  filterFileTree,
  isUserHiddenPath,
} from '../lib/file-tree-filters'
import { isHiddenFileTreeName } from '../lib/open-all'
import { useFileExplorerGitignore } from './use-file-explorer-gitignore'

interface FilteredFileTreeInput {
  workspaceId: string | null
  files: FileEntry[]
  rootFolderPath?: string
}

function useUserIgnore() {
  const hiddenFilePatterns = useSettingsStore((s) => s.settings.hiddenFilePatterns)
  const hiddenDirectoryPatterns = useSettingsStore((s) => s.settings.hiddenDirectoryPatterns)
  return useMemo(
    () => buildUserIgnore(hiddenFilePatterns, hiddenDirectoryPatterns),
    [hiddenFilePatterns, hiddenDirectoryPatterns],
  )
}

function useWorkspaceRoots(files: FileEntry[], rootFolderPath?: string) {
  const workspaceRootPaths = useMemo(
    () => collectWorkspaceRoots(files, rootFolderPath),
    [files, rootFolderPath],
  )
  const getWorkspaceRootForPath = useCallback(
    (path: string) => workspaceRootPaths.find((root) => pathStartsWithRoot(path, root)),
    [workspaceRootPaths],
  )
  return { workspaceRootPaths, getWorkspaceRootForPath }
}

export function useFilteredFileTree({ workspaceId, files, rootFolderPath }: FilteredFileTreeInput) {
  const showHidden = useSettingsStore((s) => s.settings.showHiddenFilesInFileTree)
  const showGitignored = useSettingsStore((s) => s.settings.showGitignoredFilesInFileTree)

  const userIgnore = useUserIgnore()
  const { workspaceRootPaths, getWorkspaceRootForPath } = useWorkspaceRoots(files, rootFolderPath)
  const isUserHidden = useCallback(
    (path: string, isDir: boolean) =>
      isUserHiddenPath({ userIgnore, root: getWorkspaceRootForPath(path), path, isDir }),
    [getWorkspaceRootForPath, userIgnore],
  )
  const gitIgnoreFileReferences = useMemo(
    () => collectGitIgnoreFileReferences(files, rootFolderPath),
    [files, rootFolderPath],
  )
  const { isGitIgnored } = useFileExplorerGitignore(
    workspaceId,
    rootFolderPath,
    gitIgnoreFileReferences,
    getWorkspaceRootForPath,
  )
  const isVisible = useCallback(
    (path: string, name: string, isDir: boolean): boolean =>
      !isUserHidden(path, isDir) &&
      (showHidden || !isHiddenFileTreeName(name)) &&
      (showGitignored || !isGitIgnored(path, isDir)),
    [isUserHidden, isGitIgnored, showHidden, showGitignored],
  )
  const filteredFiles = useMemo(
    () => filterFileTree(files, { isGitIgnored, isUserHidden, showHidden, showGitignored }),
    [files, isGitIgnored, isUserHidden, showGitignored, showHidden],
  )

  return { filteredFiles, workspaceRootPaths, isVisible }
}
