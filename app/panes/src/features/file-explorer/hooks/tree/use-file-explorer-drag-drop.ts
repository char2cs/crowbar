import type React from 'react'
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type Dispatch,
  type RefObject,
  type SetStateAction,
} from 'react'
import { moveFile } from '@/features/file-system/controllers/platform'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import {
  endFileDrag,
  resolveDropTarget,
  setDropHover,
  setDropHoverAt,
  startFileDrag,
} from '@/features/panes/stores/drag-store'
import { openDocument } from '@/features/editor/documents/open/open-document'
import { actionErrorMessage } from '@/features/hosts/lib/failure/host-failure-notice'
import { workspaceRef } from '@/lib/api/document/documents'
import { getDirName, getPathSeparator, joinPath } from '@/lib/file/file-paths'

const ROOT_DROP = '__ROOT__'
const AUTO_EXPAND_DELAY_MS = 550
const PREVIEW_OFFSET_PX = 10

const PREVIEW_STYLE: Partial<CSSStyleDeclaration> = {
  position: 'fixed',
  pointerEvents: 'none',
  zIndex: '9999',
  opacity: '0.95',
  padding: '6px 12px',
  backgroundColor: 'var(--control-surface)',
  border: '1px solid var(--border)',
  borderRadius: '6px',
  fontSize: 'var(--ui-text-sm)',
  fontFamily: 'var(--app-font-family)',
  color: 'var(--control-foreground)',
  boxShadow: '0 4px 12px rgba(0, 0, 0, 0.15)',
}

interface DraggedItem {
  path: string
  name: string
  isDir: boolean
}

interface DragState {
  isDragging: boolean
  draggedItem: DraggedItem | null
  dragOverPath: string | null
  dragOverIsDir: boolean
  mousePosition: { x: number; y: number }
}

interface DragOver {
  path: string | null
  isDir: boolean
  editorHover: boolean
}

interface PendingExpand {
  path: string
  timeoutId: number
}

interface DragContext {
  setDragState: Dispatch<SetStateAction<DragState>>
  dragStateRef: RefObject<DragState>
  scheduleAutoExpand: (path: string, isDir: boolean) => void
  clearAutoExpand: () => void
  workspaceId: string | null
  rootFolderPath: string | undefined
  onFileMove?: (oldPath: string, newPath: string) => void
  onMoveError?: (message: string) => void
}

interface FileExplorerDragDropOptions {
  workspaceId: string | null
  rootFolderPath: string | undefined
  onFileMove?: (oldPath: string, newPath: string) => void
  onAutoExpandDirectory?: (path: string) => void
  onMoveError?: (message: string) => void
}

const initialDragState: DragState = {
  isDragging: false,
  draggedItem: null,
  dragOverPath: null,
  dragOverIsDir: false,
  mousePosition: { x: 0, y: 0 },
}

const NO_DROP: DragOver = { path: null, isDir: false, editorHover: false }

function clearEditorDropHover(): void {
  setDropHover({ paneId: null, zone: null })
}

function withPointer(prev: DragState, x: number, y: number): DragState {
  return { ...prev, mousePosition: { x, y } }
}

function withDragOver(prev: DragState, over: DragOver): DragState {
  return { ...prev, dragOverPath: over.path, dragOverIsDir: over.isDir }
}

function draggedItemOf(file: FileEntry): DraggedItem {
  return { path: file.path, name: file.name, isDir: file.isDir ?? false }
}

function dragStartState(e: React.MouseEvent, file: FileEntry): DragState {
  return {
    isDragging: true,
    draggedItem: draggedItemOf(file),
    dragOverPath: null,
    dragOverIsDir: false,
    mousePosition: { x: e.clientX, y: e.clientY },
  }
}

function overTreeItem(treeItem: Element, draggedItem: DraggedItem | null): DragOver {
  const path = treeItem.getAttribute('data-file-path')
  if (!path || !draggedItem) return NO_DROP
  if (path === draggedItem.path) return NO_DROP
  const separator = getPathSeparator(draggedItem.path)
  const isDropIntoSelf = draggedItem.isDir && path.startsWith(draggedItem.path + separator)
  if (isDropIntoSelf) return NO_DROP
  return { path, isDir: treeItem.getAttribute('data-is-dir') === 'true', editorHover: false }
}

function resolveDragOver(elementUnder: Element | null, draggedItem: DraggedItem | null): DragOver {
  const treeItem = elementUnder?.closest('[data-file-path]')
  if (treeItem) return overTreeItem(treeItem, draggedItem)
  if (elementUnder?.closest('.file-tree-container')) {
    return { path: ROOT_DROP, isDir: true, editorHover: false }
  }
  if (elementUnder?.closest('[data-ai-context-drop-target]') && draggedItem) return NO_DROP
  const editorTarget =
    elementUnder?.closest('[data-pane-container]') ||
    elementUnder?.closest('[data-tab-bar-pane-id]')
  const canDropIntoEditor = editorTarget && draggedItem && !draggedItem.isDir
  return canDropIntoEditor ? { ...NO_DROP, editorHover: true } : NO_DROP
}

function syncEditorHover(over: DragOver, e: MouseEvent): void {
  if (!over.editorHover) return clearEditorDropHover()
  setDropHoverAt({ x: e.clientX, y: e.clientY })
}

function syncAutoExpand(context: DragContext, over: DragOver): void {
  if (!over.path) return context.clearAutoExpand()
  context.scheduleAutoExpand(over.path, over.isDir)
}

function handleDragMove(context: DragContext, e: MouseEvent): void {
  context.setDragState((prev) => withPointer(prev, e.clientX, e.clientY))
  const elementUnder = document.elementFromPoint(e.clientX, e.clientY)
  const over = resolveDragOver(elementUnder, context.dragStateRef.current.draggedItem)

  syncEditorHover(over, e)
  context.setDragState((prev) => withDragOver(prev, over))
  syncAutoExpand(context, over)
}

function resetDrag(context: DragContext): void {
  context.setDragState(initialDragState)
  context.clearAutoExpand()
  clearEditorDropHover()
}

function isDroppedOnPane(e: MouseEvent, draggedItem: DraggedItem | null): boolean {
  const elementUnder = document.elementFromPoint(e.clientX, e.clientY)
  const isOverPane = elementUnder?.closest('[data-pane-container]') !== null
  const isOverFileTree = elementUnder?.closest('.file-tree-container') !== null
  return isOverPane && !isOverFileTree && !!draggedItem && !draggedItem.isDir
}

function resolveMoveTarget(over: DragOver, rootFolderPath: string | undefined): string | null {
  const overPath = over.path ?? ''
  if (overPath === ROOT_DROP) return rootFolderPath || null
  if (over.isDir) return overPath
  return getDirName(overPath) || rootFolderPath || ''
}

async function moveDraggedItem(
  context: DragContext,
  workspaceId: string,
  draggedItem: DraggedItem,
  targetPath: string,
): Promise<void> {
  const { path: sourcePath, name: sourceName } = draggedItem
  const newPath = joinPath(targetPath, sourceName)
  try {
    await moveFile(workspaceId, sourcePath, newPath)
    context.onFileMove?.(sourcePath, newPath)
  } catch (error) {
    console.error('Failed to move file:', error)
    const message = actionErrorMessage(error, String(error))
    context.onMoveError?.(`Failed to move ${sourceName}: ${message}`)
  }
}

function openOnPane(context: DragContext, draggedItem: DraggedItem, e: MouseEvent): void {
  const { paneId } = resolveDropTarget({ x: e.clientX, y: e.clientY })
  if (!paneId || !context.workspaceId) return
  void openDocument(workspaceRef(context.workspaceId, draggedItem.path), { paneId })
}

async function handleDragEnd(context: DragContext, e: MouseEvent): Promise<void> {
  const { draggedItem, dragOverPath, dragOverIsDir } = context.dragStateRef.current
  const { workspaceId, rootFolderPath } = context

  if (draggedItem && isDroppedOnPane(e, draggedItem)) {
    openOnPane(context, draggedItem, e)
    return resetDrag(context)
  }

  const over = { path: dragOverPath, isDir: dragOverIsDir, editorHover: false }
  const targetPath = dragOverPath ? resolveMoveTarget(over, rootFolderPath) : null
  if (!draggedItem || !workspaceId) return resetDrag(context)
  if (targetPath !== null) await moveDraggedItem(context, workspaceId, draggedItem, targetPath)
  resetDrag(context)
}

function registerDragListeners(context: DragContext): () => void {
  const onMove = (e: MouseEvent) => handleDragMove(context, e)
  const onEnd = (e: MouseEvent) => void handleDragEnd(context, e)
  document.addEventListener('mousemove', onMove)
  document.addEventListener('mouseup', onEnd)
  document.addEventListener('mouseleave', onEnd)

  return () => {
    document.removeEventListener('mousemove', onMove)
    document.removeEventListener('mouseup', onEnd)
    document.removeEventListener('mouseleave', onEnd)
    context.clearAutoExpand()
    clearEditorDropHover()
  }
}

function createDragPreview(name: string): HTMLDivElement {
  const preview = document.createElement('div')
  Object.assign(preview.style, PREVIEW_STYLE)
  preview.textContent = name
  preview.setAttribute('data-drag-overlay', '')
  document.body.appendChild(preview)
  return preview
}

function removeDragPreview(previewRef: RefObject<HTMLDivElement | null>): void {
  if (!previewRef.current) return
  document.body.removeChild(previewRef.current)
  previewRef.current = null
}

function positionDragPreview(preview: HTMLDivElement | null, position: DragState['mousePosition']) {
  if (!preview) return
  preview.style.left = `${position.x + PREVIEW_OFFSET_PX}px`
  preview.style.top = `${position.y - PREVIEW_OFFSET_PX}px`
}

function expandAndForget(
  expand: (path: string) => void,
  path: string,
  pending: RefObject<PendingExpand | null>,
): () => void {
  return () => {
    expand(path)
    pending.current = null
  }
}

function useDragPreview(dragState: DragState): void {
  const previewRef = useRef<HTMLDivElement | null>(null)
  const { isDragging, mousePosition } = dragState
  const draggedName = dragState.draggedItem?.name

  useEffect(() => {
    if (isDragging && !previewRef.current) previewRef.current = createDragPreview(draggedName ?? '')
    return () => removeDragPreview(previewRef)
  }, [isDragging, draggedName])

  useEffect(() => positionDragPreview(previewRef.current, mousePosition), [mousePosition])
}

function useAutoExpand(onAutoExpandDirectory?: (path: string) => void) {
  const pendingRef = useRef<PendingExpand | null>(null)

  const clear = useCallback(() => {
    if (!pendingRef.current) return
    window.clearTimeout(pendingRef.current.timeoutId)
    pendingRef.current = null
  }, [])

  const schedule = useCallback(
    (path: string, isDir: boolean) => {
      const cannotExpand = !isDir || path === ROOT_DROP || !onAutoExpandDirectory
      if (cannotExpand) return clear()
      if (pendingRef.current?.path === path) return
      clear()
      const fire = expandAndForget(onAutoExpandDirectory, path, pendingRef)
      pendingRef.current = { path, timeoutId: window.setTimeout(fire, AUTO_EXPAND_DELAY_MS) }
    },
    [clear, onAutoExpandDirectory],
  )

  return { clear, schedule }
}

export function useFileExplorerDragDrop({
  workspaceId,
  rootFolderPath,
  onFileMove,
  onAutoExpandDirectory,
  onMoveError,
}: FileExplorerDragDropOptions) {
  const [dragState, setDragState] = useState<DragState>(initialDragState)
  const dragStateRef = useRef<DragState>(dragState)
  dragStateRef.current = dragState
  const autoExpand = useAutoExpand(onAutoExpandDirectory)
  useDragPreview(dragState)

  const context = useMemo<DragContext>(
    () => ({
      setDragState,
      dragStateRef,
      scheduleAutoExpand: autoExpand.schedule,
      clearAutoExpand: autoExpand.clear,
      workspaceId,
      rootFolderPath,
      onFileMove,
      onMoveError,
    }),
    [autoExpand.clear, autoExpand.schedule, onFileMove, onMoveError, rootFolderPath, workspaceId],
  )

  useEffect(
    () => (dragState.isDragging ? registerDragListeners(context) : undefined),
    [context, dragState.isDragging],
  )

  const startDrag = useCallback((e: React.MouseEvent, file: FileEntry) => {
    e.preventDefault()
    e.stopPropagation()
    setDragState(dragStartState(e, file))
    startFileDrag(draggedItemOf(file))
  }, [])

  useEffect(() => {
    if (!dragState.isDragging) endFileDrag()
  }, [dragState.isDragging])

  return { dragState, startDrag }
}
