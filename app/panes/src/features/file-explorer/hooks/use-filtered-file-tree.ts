import { useCallback, useMemo } from 'react'
import type { FileEntry } from '@/features/file-system/file-entry'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { pathStartsWithRoot } from '@/lib/file/file-paths'
import {
  buildUserIgnore,
  collectWorkspaceRoots,
  filterFileTree,
  isUserHiddenPath,
} from '@/features/file-explorer/lib/search/file-tree-filters'
import { isHiddenFileTreeName } from '@/features/file-explorer/lib/open-all'

interface FilteredFileTreeInput {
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

export function useFilteredFileTree({ files, rootFolderPath }: FilteredFileTreeInput) {
  const showHidden = useSettingsStore((s) => s.settings.showHiddenFilesInFileTree)
  const showGitignored = useSettingsStore((s) => s.settings.showGitignoredFilesInFileTree)

  const userIgnore = useUserIgnore()
  const { workspaceRootPaths, getWorkspaceRootForPath } = useWorkspaceRoots(files, rootFolderPath)
  const isUserHidden = useCallback(
    (path: string, isDir: boolean) =>
      isUserHiddenPath({ userIgnore, root: getWorkspaceRootForPath(path), path, isDir }),
    [getWorkspaceRootForPath, userIgnore],
  )
  const isVisible = useCallback(
    (path: string, name: string, isDir: boolean): boolean =>
      !isUserHidden(path, isDir) && (showHidden || !isHiddenFileTreeName(name)),
    [isUserHidden, showHidden],
  )
  const filteredFiles = useMemo(
    () => filterFileTree(files, { isUserHidden, showHidden, showGitignored }),
    [files, isUserHidden, showGitignored, showHidden],
  )

  return { filteredFiles, workspaceRootPaths, isVisible }
}
