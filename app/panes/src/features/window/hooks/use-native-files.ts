import { useEffect, useMemo } from 'react'
import { useStore } from 'zustand'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { fileMarks, type FileMark } from '@/features/window/lib/file-marks'
import { useThreadBranch, useThreadPlace } from '@/features/window/lib/thread-branch'
import { openDocument } from '@/features/editor/documents/open/open-document'
import { workspaceRef } from '@/lib/api/document/documents'
import { useFilteredFileTree } from '@/features/file-explorer/hooks/use-filtered-file-tree'
import { useFileTreeStore } from '@/features/file-explorer/file-explorer-tree-store'
import { getExplorerTargetPath } from '@/features/file-explorer/lib/menu/explorer-target-path'
import type { FileEntry } from '@/features/file-system/file-entry'
import { resolveOnscreenPaneForWorkspace } from '@/features/panes/lib/chat/pane-chat-workspace'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { preloadEditorFor } from '@/features/panes/lib/buffer/editor-surface-loader'
import { useChatThreadHeaderModel } from '@/features/tabs/hooks/use-chat-thread-header-model'
import { useIconDataUris } from '@/lib/shell/icon-data-uri'
import { report } from '@/lib/errors/report'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { useFocusedWorkspaceContextStore } from '@/features/window/stores/focus/focused-workspace-context-store'
import { isImageUrl, projectIconUrl } from '@/features/window/lib/project-icon-url'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useWorkspaceStoreById } from '@/features/workspace/stores/hooks/use-workspace-store-by-id'
import { isFileTreeLoading } from '@/features/workspace/stores/slices/file-tree-slice'
import {
  onNativeChromeIntent,
  setNativeFiles,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeFiles } from '@/features/window/native-chrome/screen/native-files'
import type { NativeFilesEntry } from '@/features/window/native-chrome/screen/native-files-entry'

const EMPTY: NativeFiles = {
  header: null,
  loading: false,
  files: [],
  expanded: [],
  activePath: null,
  compactFolders: false,
}

function toEntries(files: FileEntry[], mark: (path: string) => FileMark): NativeFilesEntry[] {
  return files.flatMap((file) =>
    file.isNewItem || file.isEditing
      ? []
      : [
          {
            name: file.name,
            path: file.path,
            isDir: file.isDir ?? false,
            isSymlink: file.isSymlink,
            ignored: file.ignored,
            ...mark(file.path),
            children: file.children && toEntries(file.children, mark),
          },
        ],
  )
}

type FilesHeader = NonNullable<NativeFiles['header']>

function withInlinedAvatar(model: FilesHeader, avatarUrl: string | undefined): FilesHeader {
  if (!model.lead) return model
  const project = { ...model.lead.project, avatarUrl }
  return { ...model, lead: { ...model.lead, project } }
}

function useDrawerHeader(chatId: string): FilesHeader {
  const chat = useChatThreadHeaderModel(chatId)
  const branch = useThreadBranch(chatId)
  const model = useMemo(() => (branch ? { ...chat, branch } : chat), [chat, branch])
  const { lead } = model
  const url = lead ? projectIconUrl(lead.project) : undefined
  const icons = useIconDataUris(isImageUrl(url) ? [url] : [])
  return useMemo(
    () => (isImageUrl(url) ? withInlinedAvatar(model, icons.get(url) ?? undefined) : model),
    [model, url, icons],
  )
}

function useFileMarks(chatId: string, root: string): (path: string) => FileMark {
  const { hostId, spaceId } = useThreadPlace(chatId)
  const files = useStore(extensionStore, (s) => s.hosts[hostId]?.spaces[spaceId]?.file)
  const contributions = useStore(extensionStore, (s) => s.hosts[hostId]?.contributions)
  return useMemo(() => {
    const owners = contributions?.map((extension) => extension.id) ?? []
    return fileMarks(files, { root, owners })
  }, [files, contributions, root])
}

function useActiveFilePath(): string | null {
  const buffer = useStore(windowPaneStore, (s) => {
    const tabId = s.paneActions.getActivePane()?.activeEditorTabId
    return s.buffers.find((b) => b.id === tabId) ?? null
  })
  return getExplorerTargetPath(buffer) ?? null
}

function useFilesSnapshot(wsId: string, chatId: string): NativeFiles {
  const header = useDrawerHeader(chatId)
  const rootPath = useFocusedWorkspaceContextStore((s) => s.rootPath)
  const files = useWorkspaceStoreById(wsId, (s) => s.files)
  const loading = useWorkspaceStoreById(wsId, isFileTreeLoading)
  const expanded = useFileTreeStore((s) => s.getExpandedPaths(wsId))
  const compactFolders = useSettingsStore((s) => s.settings.compactFoldersInFileTree)
  const activePath = useActiveFilePath()
  const { filteredFiles } = useFilteredFileTree({
    files,
    rootFolderPath: rootPath,
  })
  const mark = useFileMarks(chatId, rootPath)

  return useMemo<NativeFiles>(
    () => ({
      header,
      loading,
      files: toEntries(filteredFiles, mark),
      expanded: [...expanded],
      activePath,
      compactFolders,
    }),
    [header, loading, filteredFiles, mark, expanded, activePath, compactFolders],
  )
}

function openPickedFile(wsId: string, path: string): Promise<void> {
  const paneId = resolveOnscreenPaneForWorkspace(wsId) ?? undefined
  return Promise.all([
    openDocument(workspaceRef(wsId, path), { preview: true, paneId }),
    preloadEditorFor(path).catch((err: unknown) => report(err, { action: 'Load the editor' })),
  ]).then(() => useMobileScreenStore.getState().setFilesOpen(false))
}

function routeFilesIntent(wsId: string, intent: NativeChromeIntent): void {
  if (intent.type === 'toggleDir') useFileTreeStore.getState().toggleFolder(wsId, intent.path)
  if (intent.type === 'openFile') void openPickedFile(wsId, intent.path)
}

export function useNativeFiles(wsId: string, chatId: string) {
  const snapshot = useFilesSnapshot(wsId, chatId)
  useEffect(() => {
    setNativeFiles(snapshot)
  }, [snapshot])
  useEffect(
    () => () => {
      setNativeFiles(EMPTY)
    },
    [],
  )
  useEffect(() => onNativeChromeIntent((intent) => routeFilesIntent(wsId, intent)), [wsId])
}
