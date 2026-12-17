import { create } from 'zustand'
import { combine } from 'zustand/middleware'
import { immer } from 'zustand/middleware/immer'
import type { FileEntry } from '@/features/file-system/types/file-entry'

interface FileTreeState {
  expandedPathsByWorkspace: Record<string, Set<string>>
  selectedFiles: Set<string>
}

type FileTreeRecipe = (state: FileTreeState) => void
type SetFileTree = (recipe: FileTreeRecipe) => void
type GetFileTree = () => FileTreeState

function createEmptyPaths(): ReadonlySet<string> {
  return new Set()
}

const EMPTY_EXPANDED_PATHS = createEmptyPaths()

function normalizeTreePath(path: string): string {
  return path.replace(/\\/g, '/').replace(/\/+$/, '')
}

function isPathWithinFolder(path: string, folderPath: string): boolean {
  const normalizedPath = normalizeTreePath(path)
  const normalizedFolderPath = normalizeTreePath(folderPath)

  return (
    normalizedPath === normalizedFolderPath || normalizedPath.startsWith(`${normalizedFolderPath}/`)
  )
}

function ancestorPaths(targetPath: string): string[] {
  const separator = targetPath.includes('\\') ? '\\' : '/'
  const ancestors = targetPath.split(/[/\\]/).slice(0, -1)
  return ancestors.map((_, index) => ancestors.slice(0, index + 1).join(separator))
}

function folderPaths(items: FileEntry[]): string[] {
  return items
    .filter((item) => item.isDir)
    .flatMap((item) => [item.path, ...folderPaths(item.children ?? [])])
}

function expandedFor(state: FileTreeState, wsId: string): Set<string> {
  return state.expandedPathsByWorkspace[wsId] ?? new Set<string>()
}

function toggleInSet(paths: Set<string>, path: string): void {
  if (paths.has(path)) {
    paths.delete(path)
    return
  }
  paths.add(path)
}

function selectOnly(state: FileTreeState, path: string): void {
  state.selectedFiles.clear()
  state.selectedFiles.add(path)
}

function collapseWithin(state: FileTreeState, wsId: string, path: string): void {
  const expanded = state.expandedPathsByWorkspace[wsId]
  if (!expanded) return
  Array.from(expanded)
    .filter((expandedPath) => isPathWithinFolder(expandedPath, path))
    .forEach((expandedPath) => expanded.delete(expandedPath))
}

function toggleFolderIn(state: FileTreeState, wsId: string, path: string): void {
  const expanded = expandedFor(state, wsId)
  toggleInSet(expanded, path)
  state.expandedPathsByWorkspace[wsId] = expanded
}

function addExpanded(state: FileTreeState, wsId: string, paths: string[]): void {
  const expanded = expandedFor(state, wsId)
  paths.forEach((path) => expanded.add(path))
  state.expandedPathsByWorkspace[wsId] = expanded
}

function replaceExpanded(state: FileTreeState, wsId: string, paths: Set<string>): void {
  state.expandedPathsByWorkspace[wsId] = paths
}

function createExpansionActions(set: SetFileTree, get: GetFileTree) {
  return {
    toggleFolder: (wsId: string, path: string) => set((state) => toggleFolderIn(state, wsId, path)),
    setExpandedPaths: (wsId: string, paths: Set<string>) =>
      set((state) => replaceExpanded(state, wsId, paths)),
    getExpandedPaths: (wsId: string) =>
      get().expandedPathsByWorkspace[wsId] ?? EMPTY_EXPANDED_PATHS,
    isExpanded: (wsId: string, path: string) =>
      get().expandedPathsByWorkspace[wsId]?.has(path) ?? false,
  }
}

function createExpansionBulkActions(set: SetFileTree) {
  return {
    expandToPath: (wsId: string, targetPath: string) =>
      set((state) => addExpanded(state, wsId, ancestorPaths(targetPath))),
    collapseAll: (wsId: string) => set((state) => replaceExpanded(state, wsId, new Set())),
    collapsePath: (wsId: string, path: string) => set((state) => collapseWithin(state, wsId, path)),
    expandAll: (wsId: string, files: FileEntry[]) =>
      set((state) => addExpanded(state, wsId, folderPaths(files))),
  }
}

function createSelectionActions(set: SetFileTree, get: GetFileTree) {
  return {
    selectFile: (path: string, multiSelect = false) =>
      set((state) =>
        multiSelect ? toggleInSet(state.selectedFiles, path) : selectOnly(state, path),
      ),
    clearSelection: () => set((state) => state.selectedFiles.clear()),
    isSelected: (path: string) => get().selectedFiles.has(path),
  }
}

export const useFileTreeStore = create(
  immer(
    combine(
      {
        expandedPathsByWorkspace: {} as Record<string, Set<string>>,
        selectedFiles: new Set<string>(),
      } as FileTreeState,
      (set, get) => ({
        ...createExpansionActions(set, get),
        ...createExpansionBulkActions(set),
        ...createSelectionActions(set, get),
      }),
    ),
  ),
)
