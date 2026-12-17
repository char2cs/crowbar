import { useCallback, useMemo, useState, type KeyboardEvent } from 'react'
import { findFileInTree } from '@/features/file-system/controllers/find-file-in-tree'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import { getDirName, joinPath, stripTrailingPathSeparators } from '@/utils/path-helpers'
import { report } from '@/lib/errors/report'

interface UseFileExplorerInlineEditingProps {
  workspaceId: string | null
  files: FileEntry[]
  rootFolderPath?: string
  onUpdateFiles?: (files: FileEntry[]) => void
  onRenamePath?: (path: string, newName?: string) => void
  onCreateNewFileInDirectory: (
    directoryPath: string,
    fileName: string,
  ) => void | string | Promise<string | undefined>
  onCreateNewFolderInDirectory?: (directoryPath: string, folderName: string) => void
  showAlertDialog: (title: string, message: string) => void
}

interface InlineEditContext {
  files: FileEntry[]
  onUpdateFiles: (files: FileEntry[]) => void
  onRenamePath?: (path: string, newName?: string) => void
  onCreateNewFileInDirectory: UseFileExplorerInlineEditingProps['onCreateNewFileInDirectory']
  onCreateNewFolderInDirectory?: (directoryPath: string, folderName: string) => void
  showAlertDialog: (title: string, message: string) => void
  resetEditing: () => void
}

interface NewItemTarget {
  parentPath: string
  rootFolderPath: string | undefined
  isFolder: boolean
}

interface EditingKeyActions {
  onEnter: () => void
  onEscape: () => void
}

function clearEditingFlag(items: FileEntry[], path: string): FileEntry[] {
  return items.map((item) => {
    if (item.path === path) return { ...item, isRenaming: false, isEditing: false }
    return item.children ? { ...item, children: clearEditingFlag(item.children, path) } : item
  })
}

function removeNewItems(items: FileEntry[]): FileEntry[] {
  return items
    .filter((item) => !(item.isNewItem && item.isEditing))
    .map((item) => ({
      ...item,
      children: item.children ? removeNewItems(item.children) : undefined,
    }))
}

function insertIntoItem(item: FileEntry, targetPath: string, newItem: FileEntry): FileEntry {
  if (item.path === targetPath && item.isDir) {
    return { ...item, children: [newItem, ...(item.children || [])] }
  }
  if (!item.children) return item
  return { ...item, children: addNewItemToTree(item.children, targetPath, newItem) }
}

function addNewItemToTree(items: FileEntry[], targetPath: string, newItem: FileEntry): FileEntry[] {
  return items.map((item) => insertIntoItem(item, targetPath, newItem))
}

function isRootTarget(parentPath: string, rootFolderPath: string | undefined): boolean {
  return !parentPath || parentPath === rootFolderPath
}

function createNewItem({ parentPath, rootFolderPath, isFolder }: NewItemTarget): FileEntry {
  return {
    name: '',
    path: isRootTarget(parentPath, rootFolderPath) ? '' : `${parentPath}/`,
    isDir: isFolder,
    isEditing: true,
    isNewItem: true,
  }
}

function placeNewItem(
  baseFiles: FileEntry[],
  newItem: FileEntry,
  target: NewItemTarget,
): FileEntry[] {
  const { parentPath, rootFolderPath } = target
  const isTopLevel = parentPath === getDirName(baseFiles[0]?.path ?? '')
  if (isRootTarget(parentPath, rootFolderPath) || isTopLevel) return [newItem, ...baseFiles]
  return addNewItemToTree(baseFiles, parentPath, newItem)
}

function expandParent(workspaceId: string | null, parentPath: string): void {
  const wsId = workspaceId ?? ''
  const { getExpandedPaths, setExpandedPaths } = useFileTreeStore.getState()
  setExpandedPaths(wsId, new Set(getExpandedPaths(wsId)).add(parentPath))
}

function discardNewItems(context: InlineEditContext): void {
  context.onUpdateFiles(removeNewItems(context.files))
  context.resetEditing()
}

function finishRename(context: InlineEditContext, item: FileEntry, name: string): void {
  if (name !== item.name) {
    Promise.resolve(context.onRenamePath?.(item.path, name)).catch((error: unknown) =>
      report(error, { action: 'Rename failed' }),
    )
  }
  context.onUpdateFiles(clearEditingFlag(context.files, item.path))
  context.resetEditing()
}

function submitNewEntry(
  context: InlineEditContext,
  item: FileEntry,
  parentPath: string,
  name: string,
): boolean {
  const label = item.isDir ? 'Folder' : 'File'
  if (findFileInTree(context.files, joinPath(parentPath, name))) {
    const message = `A ${label.toLowerCase()} with this name already exists.`
    context.showAlertDialog(`${label} Already Exists`, message)
    return false
  }
  createEntry(context, item, parentPath, name)
  return true
}

function createEntry(
  context: InlineEditContext,
  item: FileEntry,
  parentPath: string,
  name: string,
): void {
  if (item.isDir) return context.onCreateNewFolderInDirectory?.(parentPath, name)
  context.onCreateNewFileInDirectory(parentPath, name)
}

function finishInlineEdit(context: InlineEditContext, item: FileEntry, newName: string): void {
  const name = newName.trim()
  if (name && item.isRenaming) return finishRename(context, item, name)
  const parentPath = stripTrailingPathSeparators(item.path)
  if (name && !submitNewEntry(context, item, parentPath, name)) return
  discardNewItems(context)
}

function cancelInlineEdit(context: InlineEditContext, file: FileEntry): void {
  if (!file.isRenaming) return discardNewItems(context)
  context.onUpdateFiles(clearEditingFlag(context.files, file.path))
  context.resetEditing()
}

function dispatchEditingKey(e: KeyboardEvent, actions: EditingKeyActions): void {
  const isEnter = e.key === 'Enter'
  if (!isEnter && e.key !== 'Escape') return
  e.preventDefault()
  e.stopPropagation()
  if (isEnter) return actions.onEnter()
  actions.onEscape()
}

function useInlineEditContext(
  props: UseFileExplorerInlineEditingProps,
  resetEditing: () => void,
): InlineEditContext | null {
  const { files, onUpdateFiles, onRenamePath, showAlertDialog } = props
  const { onCreateNewFileInDirectory, onCreateNewFolderInDirectory } = props

  return useMemo<InlineEditContext | null>(
    () =>
      onUpdateFiles
        ? {
            files,
            onUpdateFiles,
            onRenamePath,
            onCreateNewFileInDirectory,
            onCreateNewFolderInDirectory,
            showAlertDialog,
            resetEditing,
          }
        : null,
    [
      files,
      onUpdateFiles,
      onRenamePath,
      onCreateNewFileInDirectory,
      onCreateNewFolderInDirectory,
      showAlertDialog,
      resetEditing,
    ],
  )
}

function useStartInlineEditing(
  props: UseFileExplorerInlineEditingProps,
  context: InlineEditContext | null,
  resetEditing: () => void,
) {
  const { files, rootFolderPath, workspaceId } = props

  return useCallback(
    (parentPath: string, isFolder: boolean) => {
      if (!context) return
      const target = { parentPath, rootFolderPath, isFolder }
      const baseFiles = removeNewItems(files)
      context.onUpdateFiles(placeNewItem(baseFiles, createNewItem(target), target))
      if (parentPath) expandParent(workspaceId, parentPath)
      resetEditing()
    },
    [context, files, resetEditing, rootFolderPath, workspaceId],
  )
}

export function useFileExplorerInlineEditing(props: UseFileExplorerInlineEditingProps) {
  const [editingValue, setEditingValue] = useState('')
  const resetEditing = useCallback(() => setEditingValue(''), [])
  const context = useInlineEditContext(props, resetEditing)
  const startInlineEditing = useStartInlineEditing(props, context, resetEditing)

  const finishInlineEditing = useCallback(
    (item: FileEntry, newName: string) => context && finishInlineEdit(context, item, newName),
    [context],
  )

  const cancelInlineEditing = useCallback(
    (file: FileEntry) => context && cancelInlineEdit(context, file),
    [context],
  )

  const handleKeyDown = useCallback(
    (e: KeyboardEvent, file: FileEntry) =>
      dispatchEditingKey(e, {
        onEnter: () => finishInlineEditing(file, editingValue),
        onEscape: () => cancelInlineEditing(file),
      }),
    [editingValue, finishInlineEditing, cancelInlineEditing],
  )

  const handleBlur = useCallback(
    (file: FileEntry) => {
      if (editingValue.trim()) return finishInlineEditing(file, editingValue)
      cancelInlineEditing(file)
    },
    [editingValue, finishInlineEditing, cancelInlineEditing],
  )

  return { editingValue, setEditingValue, startInlineEditing, handleKeyDown, handleBlur }
}
