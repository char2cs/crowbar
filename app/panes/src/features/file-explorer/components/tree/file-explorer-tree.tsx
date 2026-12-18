import type React from 'react'
import { memo, useCallback, useEffect, useRef, useState, type RefObject } from 'react'
import { useEventListener } from '@/hooks/use-event-listener'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import { fileOpenBenchmark } from '@/features/editor/lib/file-open-benchmark'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import { selectWorkspaces, useSelect } from '@/core/entities/select'
import { SidebarEmptyActionState } from '@/components/ui/sidebar-empty-action-state'
import { cn } from '@/lib/class-names'
import { useFileExplorerContextMenu } from '@/features/file-explorer/hooks/action/use-file-explorer-context-menu'
import { useFileExplorerDialogs } from '@/features/file-explorer/hooks/action/use-file-explorer-dialogs'
import { useFileExplorerDragDrop } from '@/features/file-explorer/hooks/tree/use-file-explorer-drag-drop'
import { useFileExplorerInlineEditing } from '@/features/file-explorer/hooks/action/use-file-explorer-inline-editing'
import { useFileExplorerSync } from '@/features/file-explorer/hooks/tree/use-file-explorer-sync'
import { useFileExplorerVisibleRows } from '@/features/file-explorer/hooks/tree/use-file-explorer-visible-rows'
import { useFilteredFileTree } from '@/features/file-explorer/hooks/search/use-filtered-file-tree'
import { useTreeContainerEvents } from '@/features/file-explorer/hooks/tree/use-tree-container-events'
import { useTreeSearch, useTreeSearchNavigation } from '@/features/file-explorer/hooks/search/use-tree-search'
import { FileExplorerDialogs } from '../dialog/file-explorer-dialogs'
import { FileExplorerSearchHeader } from '../search/file-explorer-search-header'
import { FileExplorerTreeRows, getFileTreeRowId } from './file-explorer-tree-rows'
import '@/features/file-explorer/styles/file-explorer-tree.css'

interface FileExplorerTreeProps {
  workspaceId: string | null
  files: FileEntry[]
  isLoading: boolean
  activePath?: string
  updateActivePath?: (path: string) => void
  rootFolderPath?: string
  onFileSelect: (path: string, isDir: boolean) => void | Promise<void>
  onFileOpen?: (path: string, isDir: boolean) => void | Promise<void>
  onCreateNewFileInDirectory: (
    directoryPath: string,
    fileName: string,
  ) => void | string | Promise<string | undefined>
  onCreateNewFolderInDirectory?: (directoryPath: string, folderName: string) => void
  onDeletePath?: (path: string, isDir: boolean) => void
  onGenerateImage?: (directoryPath: string) => void
  onUpdateFiles?: (files: FileEntry[]) => void
  onRenamePath?: (path: string, newName?: string) => void
  onDuplicatePath?: (path: string) => void
  onRefreshDirectory?: (path: string) => void
  onRevealInFinder?: (path: string) => void
  onUploadFile?: (directoryPath: string) => void
  onFileMove?: (oldPath: string, newPath: string) => void
}

type ExplorerSearch = ReturnType<typeof useTreeSearch>
type ExplorerFiltering = ReturnType<typeof useFilteredFileTree>
type ExplorerDialogs = ReturnType<typeof useFileExplorerDialogs>
type ExplorerDrag = ReturnType<typeof useFileExplorerDragDrop>
type ExplorerMenu = ReturnType<typeof useFileExplorerContextMenu>
type ExplorerRows = ReturnType<typeof useFileExplorerVisibleRows>
type TreeFocus = ReturnType<typeof useTreeFocus>

const ROOT_DROP_PATH = '__ROOT__'
const ROOT_DRAG_CLASS = 'border-2! border-dashed! border-secondary! bg-secondary! bg-opacity-10!'
const CONTAINER_CLASS =
  'file-tree-container relative flex min-w-full flex-1 select-none flex-col overflow-auto px-1.5'

const handleRootDrop = (e: React.DragEvent) => {
  e.preventDefault()
  e.stopPropagation()
}

function useTreeFocus(activePath: string | undefined) {
  const [heldPath, setFocusedPath] = useState<string | undefined>(activePath)
  const [hasTreeFocus, setHasTreeFocus] = useState(false)
  const focusedPath = hasTreeFocus ? heldPath : activePath
  const capture = (firstPath: string | undefined) => {
    setHasTreeFocus(true)
    setFocusedPath((current) => (hasTreeFocus ? current : undefined) || activePath || firstPath)
  }
  const release = (e: React.FocusEvent<HTMLElement>) => {
    if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setHasTreeFocus(false)
  }
  return { focusedPath, setFocusedPath, hasTreeFocus, capture, release }
}

function useExplorerDialogs(props: FileExplorerTreeProps, filtering: ExplorerFiltering) {
  const { workspaceId, rootFolderPath, onFileSelect, onFileOpen, onDeletePath } = props
  return useFileExplorerDialogs({
    workspaceId,
    filteredFiles: filtering.filteredFiles,
    isVisible: filtering.isVisible,
    rootFolderPath,
    onFileSelect,
    onFileOpen,
    onDeletePath,
    updateActivePath: props.updateActivePath,
  })
}

function useExplorerDrag(props: FileExplorerTreeProps, dialogs: ExplorerDialogs) {
  const { workspaceId, rootFolderPath, onFileMove, onFileSelect } = props
  const { showAlertDialog } = dialogs
  const handleAutoExpandDirectory = useCallback(
    (path: string) => {
      if (useFileTreeStore.getState().isExpanded(workspaceId ?? '', path)) return
      void Promise.resolve(onFileSelect(path, true))
    },
    [onFileSelect, workspaceId],
  )
  const handleMoveError = useCallback(
    (message: string) => showAlertDialog('Move Failed', message),
    [showAlertDialog],
  )
  return useFileExplorerDragDrop({
    workspaceId,
    rootFolderPath,
    onFileMove,
    onAutoExpandDirectory: handleAutoExpandDirectory,
    onMoveError: handleMoveError,
  })
}

function useExplorerSearch(
  props: FileExplorerTreeProps,
  filtering: ExplorerFiltering,
  containerRef: RefObject<HTMLDivElement | null>,
  focus: TreeFocus,
) {
  const { workspaceId, activePath } = props
  const search = useTreeSearch({
    workspaceId,
    filteredFiles: filtering.filteredFiles,
    containerRef,
  })
  const rows = useFileExplorerVisibleRows({
    wsId: workspaceId ?? '',
    files: search.displayedFiles,
    activePath,
    containerRef,
    expandedPathsOverride: search.displayedExpandedPaths,
  })
  const navigation = useTreeSearchNavigation({
    search,
    visibleRows: rows.visibleRows,
    rowVirtualizer: rows.rowVirtualizer,
    keyboardPath: focus.focusedPath || activePath,
    setFocusedPath: focus.setFocusedPath,
  })
  return { search, rows, navigation }
}

function useExplorerEditing(props: FileExplorerTreeProps, dialogs: ExplorerDialogs) {
  const { workspaceId, files, rootFolderPath, onUpdateFiles, onRenamePath } = props
  return useFileExplorerInlineEditing({
    workspaceId,
    files,
    rootFolderPath,
    onUpdateFiles,
    onRenamePath,
    onCreateNewFileInDirectory: props.onCreateNewFileInDirectory,
    onCreateNewFolderInDirectory: props.onCreateNewFolderInDirectory,
    showAlertDialog: dialogs.showAlertDialog,
  })
}

function useExplorerMenu(
  props: FileExplorerTreeProps,
  filtering: ExplorerFiltering,
  dialogs: ExplorerDialogs,
  startInlineEditing: ReturnType<typeof useFileExplorerInlineEditing>['startInlineEditing'],
) {
  const { workspaceId, rootFolderPath } = props
  const isLocked = useSelect((s) => selectWorkspaces(s)[workspaceId ?? '']?.status === 'locked')
  return useFileExplorerContextMenu({
    workspaceId,
    rootFolderPath,
    isLocked,
    onFileSelect: (path, kind) => props.onFileSelect(path, kind === 'directory'),
    onCreateNewFileInDirectory: props.onCreateNewFileInDirectory,
    onGenerateImage: props.onGenerateImage,
    onRefreshDirectory: props.onRefreshDirectory,
    onRenamePath: props.onRenamePath,
    onRevealInFinder: props.onRevealInFinder,
    onUploadFile: props.onUploadFile,
    onDuplicatePath: props.onDuplicatePath,
    isWorkspaceRootPath: (path) => path === rootFolderPath,
    canRemoveWorkspaceRootPath: (path) =>
      path !== rootFolderPath && filtering.workspaceRootPaths.includes(path),
    onDeleteRequested: dialogs.requestDelete,
    onStartInlineEditing: (path, kind) => startInlineEditing(path, kind === 'directory'),
    onOpenAllFilesInDirectory: dialogs.openAllFilesInDirectory,
  })
}

interface ContainerEventsContext {
  containerRef: RefObject<HTMLDivElement | null>
  rows: ExplorerRows
  keyboardPath: string | undefined
  focus: TreeFocus
  search: ExplorerSearch
  menu: ExplorerMenu
  drag: ExplorerDrag
}

function useExplorerContainerEvents(props: FileExplorerTreeProps, ctx: ContainerEventsContext) {
  const { rows, focus, search, menu, drag } = ctx
  const { setOpen } = search
  const openSearch = useCallback(() => setOpen(true), [setOpen])
  return useTreeContainerEvents({
    workspaceId: props.workspaceId,
    rootFolderPath: props.rootFolderPath,
    containerRef: ctx.containerRef,
    visibleRows: rows.visibleRows,
    rowVirtualizer: rows.rowVirtualizer,
    keyboardPath: ctx.keyboardPath,
    setFocusedPath: focus.setFocusedPath,
    updateActivePath: props.updateActivePath,
    onFileSelect: props.onFileSelect,
    onFileOpen: props.onFileOpen,
    onRenamePath: props.onRenamePath,
    onRefreshDirectory: props.onRefreshDirectory,
    openSearch,
    handleContextMenu: menu.handleContextMenu,
    closeContextMenu: menu.closeContextMenu,
    isDragging: drag.dragState.isDragging,
    startDrag: drag.startDrag,
  })
}

function useExplorerDocumentListeners(closeContextMenu: () => void): void {
  const documentRef = useRef<Document>(document)
  useEventListener(
    'keydown',
    (e: KeyboardEvent) => {
      if (e.key === 'Escape') closeContextMenu()
    },
    documentRef,
  )
  useEventListener('dragover', (e: DragEvent) => e.preventDefault(), documentRef)
}

function useOpenBenchmark(activePath: string | undefined): void {
  useEffect(() => {
    if (!activePath || !fileOpenBenchmark.has(activePath)) return
    fileOpenBenchmark.mark(activePath, 'explorer-active-path')
    const rafId = requestAnimationFrame(() =>
      fileOpenBenchmark.mark(activePath, 'explorer-painted'),
    )
    return () => cancelAnimationFrame(rafId)
  }, [activePath])
}

function emptyMessage(search: ExplorerSearch, idleMessage: string): string {
  if (search.isSearching) return 'Searching files'
  if (search.isActive) return 'No matching files'
  return idleMessage
}

function EmptyState({ message }: { message: string }) {
  return (
    <div className="file-tree-empty-state flex flex-1 items-center justify-center">
      <SidebarEmptyActionState message={message} />
    </div>
  )
}

interface ExplorerContentProps {
  props: FileExplorerTreeProps
  tree: ReturnType<typeof useExplorerSearch>
  highlightedPath: string | undefined
  drag: ExplorerDrag
  editing: ReturnType<typeof useFileExplorerInlineEditing>
  menu: ExplorerMenu
}

function ExplorerContent({
  props,
  tree,
  highlightedPath,
  drag,
  editing,
  menu,
}: ExplorerContentProps) {
  const { search, rows } = tree
  const idleMessage = props.isLoading ? 'Loading files…' : 'Folder is empty'
  if (!props.rootFolderPath) return <EmptyState message="No folder open" />
  if (search.displayedFiles.length === 0) {
    return <EmptyState message={emptyMessage(search, idleMessage)} />
  }
  const item = {
    dragOverPath: drag.dragState.dragOverPath,
    isDragging: drag.dragState.isDragging,
    editingValue: editing.editingValue,
    onEditingValueChange: editing.setEditingValue,
    onKeyDown: editing.handleKeyDown,
    onBlur: editing.handleBlur,
    fileFeedback: menu.fileFeedback,
  }
  return (
    <div id="file-tree-results" className="file-tree-scroll-body py-1">
      <FileExplorerTreeRows
        visibleRows={rows.visibleRows}
        rowVirtualizer={rows.rowVirtualizer}
        activePath={props.activePath}
        highlightedPath={highlightedPath}
        searchBarOpen={search.isOpen}
        searchQuery={search.isActive ? search.query : undefined}
        matchedPaths={search.result.matchedPaths}
        item={item}
      />
    </div>
  )
}

function ExplorerSearchBar({ tree }: { tree: ReturnType<typeof useExplorerSearch> }) {
  const { search, navigation } = tree
  if (!search.isOpen) return null
  return (
    <FileExplorerSearchHeader
      search={search}
      onNavigateMatch={navigation.navigate}
      onClose={navigation.closeSearch}
    />
  )
}

function useExplorerModel(
  props: FileExplorerTreeProps,
  containerRef: RefObject<HTMLDivElement | null>,
) {
  const { files, rootFolderPath, activePath } = props
  const focus = useTreeFocus(activePath)
  const filtering = useFilteredFileTree({ files, rootFolderPath })
  const dialogs = useExplorerDialogs(props, filtering)
  const drag = useExplorerDrag(props, dialogs)
  const tree = useExplorerSearch(props, filtering, containerRef, focus)
  const editing = useExplorerEditing(props, dialogs)
  const menu = useExplorerMenu(props, filtering, dialogs, editing.startInlineEditing)
  const keyboardPath = tree.navigation.cursorPath
  const { rows, search } = tree
  const containerEvents = useExplorerContainerEvents(props, {
    containerRef,
    rows,
    keyboardPath,
    focus,
    search,
    menu,
    drag,
  })
  const highlightedPath = focus.hasTreeFocus ? keyboardPath : activePath
  return { focus, dialogs, drag, tree, editing, menu, containerEvents, highlightedPath }
}

function FileExplorerTreeComponent(props: FileExplorerTreeProps) {
  const { activePath, updateActivePath } = props
  const containerRef = useRef<HTMLDivElement>(null)
  const model = useExplorerModel(props, containerRef)
  const { focus, dialogs, drag, tree, editing, menu, highlightedPath } = model
  const { rows } = tree
  useExplorerDocumentListeners(menu.closeContextMenu)
  useOpenBenchmark(activePath)
  const isRootDragTarget = drag.dragState.dragOverPath === ROOT_DROP_PATH

  return (
    <div
      className={cn(CONTAINER_CLASS, isRootDragTarget && ROOT_DRAG_CLASS)}
      ref={containerRef}
      role="tree"
      aria-label="File Explorer"
      aria-activedescendant={highlightedPath ? getFileTreeRowId(highlightedPath) : undefined}
      tabIndex={0}
      onFocusCapture={() => focus.capture(rows.visibleRows[0]?.file.path)}
      onBlurCapture={focus.release}
      onDragOver={(e) => handleRootDragOver(e, drag)}
      onDrop={handleRootDrop}
      {...model.containerEvents}
    >
      <FileExplorerSync activePath={activePath} updateActivePath={updateActivePath} />
      <ExplorerSearchBar tree={tree} />
      <ExplorerContent
        props={props}
        tree={tree}
        highlightedPath={highlightedPath}
        drag={drag}
        editing={editing}
        menu={menu}
      />
      {menu.contextMenuElement}
      <FileExplorerDialogs {...dialogs.dialogProps} />
    </div>
  )
}

function handleRootDragOver(e: React.DragEvent, drag: ExplorerDrag): void {
  e.preventDefault()
  e.dataTransfer.dropEffect = drag.dragState.draggedItem ? 'move' : 'copy'
}

function FileExplorerSync(props: {
  activePath?: string
  updateActivePath?: (path: string) => void
}): null {
  useFileExplorerSync(props)
  return null
}

export const FileExplorerTree = memo(FileExplorerTreeComponent)
