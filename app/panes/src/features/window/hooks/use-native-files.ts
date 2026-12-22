import { useEffect, useMemo } from 'react'
import { useStore } from 'zustand'
import { openDocument } from '@/features/editor/documents/open/open-document'
import { workspaceRef } from '@/lib/api/document/documents'
import { useFilteredFileTree } from '@/features/file-explorer/hooks/search/use-filtered-file-tree'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import { getExplorerTargetPath } from '@/features/file-explorer/lib/menu/explorer-target-path'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import { resolveOnscreenPaneForWorkspace } from '@/features/panes/lib/chat/pane-chat-workspace'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { preloadEditorFor } from '@/features/panes/lib/buffer/editor-surface-loader'
import { useChatThreadHeaderModel } from '@/features/tabs/hooks/header/use-chat-thread-header-model'
import { useIconDataUris } from '@/lib/shell/icon-data-uri'
import { report } from '@/lib/errors/report'
import { useSettingsStore } from '@/features/settings/store'
import { useFocusedWorkspaceContextStore } from '@/features/window/stores/focus/focused-workspace-context-store'
import { isImageUrl, projectIconUrl } from '@/features/window/lib/project-icon-url'
import { useMobileScreenStore } from '@/features/window/stores/layout/mobile-screen-store'
import { useWorkspaceStoreById } from '@/features/workspace/stores/hooks/use-workspace-store-by-id'
import { isFileTreeLoading } from '@/features/workspace/stores/slices/file-tree-slice'
import {
  onNativeChromeIntent,
  setNativeFiles,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import type { NativeFiles } from '@/features/window/native-chrome/types/screen/native-files'
import type { NativeFilesEntry } from '@/features/window/native-chrome/types/screen/native-files-entry'

const EMPTY: NativeFiles = {
  header: null,
  loading: false,
  files: [],
  expanded: [],
  activePath: null,
  compactFolders: false,
}

function toEntries(files: FileEntry[]): NativeFilesEntry[] {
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
            children: file.children && toEntries(file.children),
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
  const model = useChatThreadHeaderModel(chatId)
  const { lead } = model
  const url = lead ? projectIconUrl(lead.project) : undefined
  const icons = useIconDataUris(isImageUrl(url) ? [url] : [])
  return useMemo(
    () => (isImageUrl(url) ? withInlinedAvatar(model, icons.get(url) ?? undefined) : model),
    [model, url, icons],
  )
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

  return useMemo<NativeFiles>(
    () => ({
      header,
      loading,
      files: toEntries(filteredFiles),
      expanded: [...expanded],
      activePath,
      compactFolders,
    }),
    [header, loading, filteredFiles, expanded, activePath, compactFolders],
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
