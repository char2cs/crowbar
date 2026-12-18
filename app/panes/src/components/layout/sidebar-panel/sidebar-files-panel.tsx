import { useCallback, useMemo, Suspense, type ComponentProps } from 'react'
import { FileExplorerTree } from '@/features/file-explorer/components/tree/file-explorer-tree'
import { ErrorBoundary } from '@/components/error-boundary'
import { SidebarSkeleton } from './sidebar-skeleton'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import {
  useRegisteredWorkspaceStore,
  useWorkspaceStoreById,
} from '@/features/workspace/stores/hooks/use-workspace-store-by-id'
import { isFileTreeLoading } from '@/features/workspace/stores/slices/file-tree-slice'
import { createFileTreeHandlers, revealInFolder } from '@/features/files/lib/file-tree-handlers'
import { useFocusedWorkspaceContextStore } from '@/features/window/stores/focus/focused-workspace-context-store'
import { resolveOnscreenPaneForWorkspace } from '@/features/panes/lib/chat/pane-chat-workspace'
import { pickAndUploadFiles } from '@/features/files/lib/file-upload'
import { useWorkspaceIsLocal } from '@/lib/host/host-resolve'

type TreeProps = ComponentProps<typeof FileExplorerTree>

type TreeHandlers = ReturnType<typeof createFileTreeHandlers>

function useWorkspaceFiles(wsId: string) {
  const files = useWorkspaceStoreById(wsId, (s) => s.files)
  const isLoading = useWorkspaceStoreById(wsId, isFileTreeLoading)
  const setFiles = useWorkspaceStoreById(wsId, (s) => s.fileTreeActions.setFiles)
  return { files, isLoading, setFiles }
}

function useUploadHandler(workspaceId: string | null): TreeProps['onUploadFile'] {
  return useMemo(
    () =>
      workspaceId
        ? (directoryPath: string) => void pickAndUploadFiles(workspaceId, directoryPath)
        : undefined,
    [workspaceId],
  )
}

function useFileOpenHandlers(
  workspaceId: string | null,
  handlers: TreeHandlers,
  onFileOpened?: () => void,
) {
  const fileOpenTarget = useCallback(
    () => ({ paneId: resolveOnscreenPaneForWorkspace(workspaceId ?? '') ?? undefined }),
    [workspaceId],
  )
  const openSelected = (path: string) => {
    handlers.handleFileSelect(path, false, fileOpenTarget())
    onFileOpened?.()
  }
  const toggleFolder = (path: string) =>
    useFileTreeStore.getState().toggleFolder(workspaceId ?? '', path)
  const onFileSelect: TreeProps['onFileSelect'] = (path, isDir) =>
    isDir ? toggleFolder(path) : openSelected(path)
  const onFileOpen: TreeProps['onFileOpen'] = (path, isDir) => {
    if (!isDir) void handlers.handleFileOpen(path, false, fileOpenTarget())
  }
  return { onFileSelect, onFileOpen }
}

export function SidebarFilesPanel({ onFileOpened }: { onFileOpened?: () => void } = {}) {
  const workspaceId = useFocusedWorkspaceContextStore((s) => s.workspaceId)
  const rootPath = useFocusedWorkspaceContextStore((s) => s.rootPath)
  const wsId = workspaceId ?? ''
  const isLocal = useWorkspaceIsLocal(wsId)
  const store = useRegisteredWorkspaceStore(wsId)
  const { files, isLoading, setFiles } = useWorkspaceFiles(wsId)
  const handlers = useMemo(() => createFileTreeHandlers(wsId, store), [wsId, store])
  const { onFileSelect, onFileOpen } = useFileOpenHandlers(workspaceId, handlers, onFileOpened)
  const onUploadFile = useUploadHandler(workspaceId)

  return (
    <ErrorBoundary>
      <Suspense fallback={<SidebarSkeleton />}>
        <FileExplorerTree
          files={files}
          isLoading={isLoading}
          workspaceId={workspaceId}
          rootFolderPath={rootPath}
          onFileSelect={onFileSelect}
          onFileOpen={onFileOpen}
          onUpdateFiles={setFiles}
          onCreateNewFileInDirectory={handlers.handleCreateNewFileInDirectory}
          onCreateNewFolderInDirectory={handlers.handleCreateNewFolderInDirectory}
          onRenamePath={handlers.handleRenamePath}
          onDeletePath={handlers.handleDeletePath}
          onDuplicatePath={handlers.handleDuplicatePath}
          onRevealInFinder={isLocal ? (path) => revealInFolder(wsId, path) : undefined}
          onUploadFile={onUploadFile}
          onRefreshDirectory={handlers.refreshDirectory}
        />
      </Suspense>
    </ErrorBoundary>
  )
}
