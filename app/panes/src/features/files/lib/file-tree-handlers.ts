import {
  copyFileNode,
  createFileNode,
  deleteFileNode,
  fetchFileTree,
  findNode,
  mergeChildren,
  renameFileNode,
} from '@/features/files/lib/file-tree-api'
import { openDocument } from '@/features/editor/documents/open/open-document'
import { workspaceRef } from '@/lib/api/document/documents'
import type { WorkspaceStore } from '@/features/workspace/stores/workspace-store'
import type { AppFile } from '@/features/file-system/types/app-file'
import { revealItemInFinder } from '@/lib/native/reveal-in-finder'
import { workspaceRootPath } from '@/lib/workspace/resolve-root-path'
import { report, reportBackground } from '@/lib/errors/report'
import { isNotFoundError } from '@/lib/errors/problem/api-error'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import { joinPath } from '@/lib/file/file-paths'
import type { FileOpenTarget } from './file-open-target'

function parentDir(path: string): string {
  const idx = path.lastIndexOf('/')
  return idx === -1 ? '' : path.slice(0, idx)
}

function duplicateDestPath(srcPath: string, files: AppFile[]): string {
  const dir = parentDir(srcPath)
  const name = dir ? srcPath.slice(dir.length + 1) : srcPath
  const dotIdx = name.lastIndexOf('.')
  const hasExt = dotIdx > 0
  const stem = hasExt ? name.slice(0, dotIdx) : name
  const ext = hasExt ? name.slice(dotIdx) : ''
  const taken = (candidate: string) =>
    findNode(files, dir ? joinPath(dir, candidate) : candidate) !== null

  let candidate = `${stem} copy${ext}`
  let n = 2
  while (taken(candidate)) {
    candidate = `${stem} copy ${n}${ext}`
    n += 1
  }
  return dir ? joinPath(dir, candidate) : candidate
}

function preserveLoadedChildren(current: AppFile[], fresh: AppFile[]): AppFile[] {
  return fresh.map((node) => {
    if (!node.isDir) return node
    const existing = findNode(current, node.path)
    if (existing?.children) return { ...node, children: existing.children }
    return node
  })
}

function handleRefreshFailure(wsId: string, path: string | undefined, err: unknown): void {
  if (path && isNotFoundError(err)) return useFileTreeStore.getState().collapsePath(wsId, path)
  reportBackground(err, { action: 'Refresh the file tree' })
}

export async function refreshDirectory(
  wsId: string,
  store: WorkspaceStore,
  path?: string,
): Promise<void> {
  if (path && !findNode(store.getState().files, path)?.children) return
  let fresh: AppFile[]
  try {
    fresh = await fetchFileTree(wsId, path || undefined)
  } catch (err) {
    return handleRefreshFailure(wsId, path, err)
  }
  const { files, fileTreeActions } = store.getState()
  const reconciled = preserveLoadedChildren(files, fresh)
  fileTreeActions.setFiles(!path ? reconciled : mergeChildren(files, path, reconciled))
}

export function revealInFolder(wsId: string, path: string): void {
  if (path.includes('://')) return
  const root = path.startsWith('/') ? '' : workspaceRootPath(wsId)
  if (root === undefined) return
  const absolute = root ? joinPath(root, path) : path
  revealItemInFinder(absolute).catch((error: unknown) => {
    report(error, { action: 'Reveal in Finder failed' })
  })
}

function relativeDir(wsId: string, dirPath: string): string {
  return dirPath === wsId ? '' : dirPath
}

function markRenaming(nodes: AppFile[], path: string): AppFile[] {
  return nodes.map((n) => {
    if (n.path === path) return { ...n, isRenaming: true, isEditing: true }
    return n.children ? { ...n, children: markRenaming(n.children, path) } : n
  })
}

const openFileHandler =
  (wsId: string) => async (path: string, isDir?: boolean, opts?: FileOpenTarget) => {
    if (isDir) return
    await openDocument(workspaceRef(wsId, path), { paneId: opts?.paneId })
  }

const selectFileHandler =
  (wsId: string) => (path: string, isDir?: boolean, opts?: FileOpenTarget) => {
    if (isDir) return
    void openDocument(workspaceRef(wsId, path), { preview: true, paneId: opts?.paneId })
  }

const createFileHandler = (wsId: string) => async (dirPath: string, fileName?: string) => {
  if (!fileName) return
  const dir = relativeDir(wsId, dirPath)
  const path = dir ? joinPath(dir, fileName) : fileName
  await createFileNode(wsId, path, 'file')
  return path
}

const createFolderHandler = (wsId: string) => async (dirPath: string, folderName?: string) => {
  if (!folderName) return
  const dir = relativeDir(wsId, dirPath)
  await createFileNode(wsId, dir ? joinPath(dir, folderName) : folderName, 'dir')
}

const duplicateHandler = (wsId: string, store: WorkspaceStore) => async (path: string) => {
  try {
    await copyFileNode(wsId, path, duplicateDestPath(path, store.getState().files))
  } catch (error) {
    report(error, { action: 'Duplicate failed' })
  }
}

const renameHandler =
  (wsId: string, store: WorkspaceStore) => async (path: string, newName?: string) => {
    if (newName) {
      const dir = parentDir(path)
      await renameFileNode(wsId, path, dir ? joinPath(dir, newName) : newName)
      return
    }
    const { files, fileTreeActions } = store.getState()
    fileTreeActions.setFiles(markRenaming(files, path))
  }

export function createFileTreeHandlers(wsId: string, store: WorkspaceStore) {
  return {
    handleFileOpen: openFileHandler(wsId),
    handleFileSelect: selectFileHandler(wsId),
    handleCreateNewFileInDirectory: createFileHandler(wsId),
    handleCreateNewFolderInDirectory: createFolderHandler(wsId),
    handleDeletePath: (path: string) => deleteFileNode(wsId, path),
    handleDuplicatePath: duplicateHandler(wsId, store),
    handleRenamePath: renameHandler(wsId, store),
    refreshDirectory: (path?: string) => refreshDirectory(wsId, store, path),
  }
}
