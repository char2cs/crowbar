import type { Virtualizer } from '@tanstack/react-virtual'
import type React from 'react'
import { useCallback, useMemo, useRef, type RefObject } from 'react'
import { fileOpenBenchmark } from '@/features/editor/lib/file-open-benchmark'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'
import { useFileClipboardStore } from '@/features/file-explorer/stores/file-explorer-clipboard-store'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import { toast } from '@/features/window/stores/notice/toast-store'
import { report } from '@/lib/errors/report'

const DRAG_THRESHOLD_PX = 5

const parentPathOf = (path: string) => {
  const sep = path.includes('\\') ? '\\' : '/'
  return path.split(sep).slice(0, -1).join(sep)
}

interface TargetItem {
  path: string
  isDir: boolean
  file: FileEntry
}

interface MouseDownInfo {
  x: number
  y: number
  file: FileEntry
}

interface TreeKeyboard {
  workspaceId: string | null
  containerRef: RefObject<HTMLDivElement | null>
  visibleRows: VisibleFileTreeRow[]
  keyboardPath: string | undefined
  focusRow: (index: number) => void
  toggleDirectory: (path: string) => void
  onFileOpen?: (path: string, isDir: boolean) => void | Promise<void>
  onRenamePath?: (path: string, newName?: string) => void
  onRefreshDirectory?: (path: string) => void
  openSearch: () => void
  closeContextMenu: () => void
}

interface KeyCursor {
  index: number
  current: FileEntry | undefined
  isDir: boolean
}

type KeyHandler = (e: React.KeyboardEvent, keyboard: TreeKeyboard, cursor: KeyCursor) => void

interface TreeContainerEventsOptions {
  workspaceId: string | null
  rootFolderPath?: string
  containerRef: RefObject<HTMLDivElement | null>
  visibleRows: VisibleFileTreeRow[]
  rowVirtualizer: Pick<Virtualizer<HTMLDivElement, Element>, 'scrollToIndex'>
  keyboardPath: string | undefined
  setFocusedPath: (path: string | undefined) => void
  updateActivePath?: (path: string) => void
  onFileSelect: (path: string, isDir: boolean) => void | Promise<void>
  onFileOpen?: (path: string, isDir: boolean) => void | Promise<void>
  onRenamePath?: (path: string, newName?: string) => void
  onRefreshDirectory?: (path: string) => void
  openSearch: () => void
  handleContextMenu: (e: React.MouseEvent, path: string, isDir: boolean) => void
  closeContextMenu: () => void
  isDragging: boolean
  startDrag: (e: React.MouseEvent, file: FileEntry) => void
}

function reportFailedPastes(results: Array<{ success: boolean; destination_path: string }>) {
  const failed = results.filter((result) => !result.success)
  if (failed.length === 0) return
  toast.error('Paste failed', failed.map((result) => result.destination_path).join(', '))
}

function pasteInto(targetDir: string, workspaceId: string | null, onRefresh?: (p: string) => void) {
  useFileClipboardStore
    .getState()
    .actions.paste(targetDir, workspaceId)
    .then((results) => {
      onRefresh?.(targetDir)
      reportFailedPastes(results)
    })
    .catch((error: unknown) => {
      report(error, { action: 'Paste failed' })
    })
}

function isExpanded(keyboard: TreeKeyboard, file: FileEntry): boolean {
  return useFileTreeStore.getState().isExpanded(keyboard.workspaceId ?? '', file.path)
}

function isOpenSearchKey(e: React.KeyboardEvent): boolean {
  const mod = e.metaKey || e.ctrlKey
  const isFind = mod && e.key.toLowerCase() === 'f'
  const isSlash = !mod && !e.altKey && !e.shiftKey && e.key === '/'
  return isFind || isSlash
}

function isTextEntryTarget(target: HTMLElement): boolean {
  return target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable
}

function locateCursor(keyboard: TreeKeyboard): KeyCursor {
  const { visibleRows, keyboardPath } = keyboard
  const found = visibleRows.findIndex((r) => r.file.path === keyboardPath)
  const index = found === -1 ? 0 : found
  const current = visibleRows[index]?.file
  return { index, current, isDir: !!current?.isDir }
}

function handleClipboardKey(
  e: React.KeyboardEvent,
  keyboard: TreeKeyboard,
  cursor: KeyCursor,
): boolean {
  const { current, isDir } = cursor
  if (!current) return false
  const { workspaceId, onRefreshDirectory } = keyboard
  const clipboard = useFileClipboardStore.getState().actions
  if (e.key === 'c' || e.key === 'x') {
    e.preventDefault()
    const record = e.key === 'c' ? clipboard.copy : clipboard.cut
    record([{ path: current.path, is_dir: isDir }], workspaceId)
    return true
  }
  if (e.key !== 'v') return false
  e.preventDefault()
  const targetDir = isDir ? current.path : parentPathOf(current.path)
  if (targetDir) pasteInto(targetDir, workspaceId, onRefreshDirectory)
  return true
}

function handleEscape(e: React.KeyboardEvent, keyboard: TreeKeyboard): void {
  e.preventDefault()
  e.stopPropagation()
  keyboard.closeContextMenu()
  keyboard.containerRef.current?.focus()
}

function handleArrowDown(e: React.KeyboardEvent, keyboard: TreeKeyboard, cursor: KeyCursor): void {
  e.preventDefault()
  keyboard.focusRow(Math.min(keyboard.visibleRows.length - 1, cursor.index + 1))
}

function handleArrowUp(e: React.KeyboardEvent, keyboard: TreeKeyboard, cursor: KeyCursor): void {
  e.preventDefault()
  keyboard.focusRow(Math.max(0, cursor.index - 1))
}

function handleHome(e: React.KeyboardEvent, keyboard: TreeKeyboard): void {
  e.preventDefault()
  keyboard.focusRow(0)
}

function handleEnd(e: React.KeyboardEvent, keyboard: TreeKeyboard): void {
  e.preventDefault()
  keyboard.focusRow(keyboard.visibleRows.length - 1)
}

function handleArrowRight(e: React.KeyboardEvent, keyboard: TreeKeyboard, cursor: KeyCursor): void {
  const { current, index, isDir } = cursor
  if (!current) return
  e.preventDefault()
  if (!isDir) return
  if (!isExpanded(keyboard, current)) return keyboard.toggleDirectory(current.path)
  const rows = keyboard.visibleRows
  if (rows[index + 1]?.depth === rows[index].depth + 1) keyboard.focusRow(index + 1)
}

function handleArrowLeft(e: React.KeyboardEvent, keyboard: TreeKeyboard, cursor: KeyCursor): void {
  const { current, isDir } = cursor
  if (!current) return
  e.preventDefault()
  if (isDir && isExpanded(keyboard, current)) return keyboard.toggleDirectory(current.path)
  const parentPath = parentPathOf(current.path)
  const parentIdx = keyboard.visibleRows.findIndex((r) => r.file.path === parentPath)
  if (parentIdx >= 0) keyboard.focusRow(parentIdx)
}

function handleEnter(e: React.KeyboardEvent, keyboard: TreeKeyboard, cursor: KeyCursor): void {
  const { current, isDir } = cursor
  if (!current) return
  e.preventDefault()
  if (isDir) return keyboard.toggleDirectory(current.path)
  void Promise.resolve(keyboard.onFileOpen?.(current.path, false))
}

function handleRename(e: React.KeyboardEvent, keyboard: TreeKeyboard, cursor: KeyCursor): void {
  if (!cursor.current) return
  e.preventDefault()
  keyboard.onRenamePath?.(cursor.current.path)
}

const KEY_HANDLERS: Record<string, KeyHandler> = {
  Escape: handleEscape,
  ArrowDown: handleArrowDown,
  ArrowUp: handleArrowUp,
  Home: handleHome,
  End: handleEnd,
  ArrowRight: handleArrowRight,
  ArrowLeft: handleArrowLeft,
  Enter: handleEnter,
  F2: handleRename,
}

function handleTreeKeyDown(e: React.KeyboardEvent, keyboard: TreeKeyboard): void {
  if (isOpenSearchKey(e)) {
    e.preventDefault()
    e.stopPropagation()
    keyboard.openSearch()
    return
  }
  if (isTextEntryTarget(e.target as HTMLElement)) return

  const cursor = locateCursor(keyboard)
  const mod = e.metaKey || e.ctrlKey
  if (mod && handleClipboardKey(e, keyboard, cursor)) return
  if (Object.hasOwn(KEY_HANDLERS, e.key)) KEY_HANDLERS[e.key](e, keyboard, cursor)
}

function exceedsDragThreshold(e: React.MouseEvent, info: MouseDownInfo): boolean {
  return Math.hypot(e.clientX - info.x, e.clientY - info.y) > DRAG_THRESHOLD_PX
}

interface ClickHandling {
  setFocusedPath: (path: string | undefined) => void
  updateActivePath?: (path: string) => void
  toggleDirectory: (path: string) => void
  onFileSelect: (path: string, isDir: boolean) => void | Promise<void>
}

function clearFocus({ setFocusedPath, updateActivePath }: ClickHandling): void {
  setFocusedPath(undefined)
  updateActivePath?.('')
}

function activateItem(item: TargetItem, handling: ClickHandling): void {
  handling.setFocusedPath(item.path)
  if (item.isDir) {
    handling.toggleDirectory(item.path)
    handling.updateActivePath?.(item.path)
    return
  }
  fileOpenBenchmark.ensureStarted(item.path, 'explorer-click')
  fileOpenBenchmark.mark(item.path, 'explorer-click')
  void Promise.resolve(handling.onFileSelect(item.path, false))
}

function useTargetItem(visibleRows: VisibleFileTreeRow[]) {
  const pathToFile = useMemo(
    () => new Map(visibleRows.map((row) => [row.file.path, row.file])),
    [visibleRows],
  )

  return useCallback(
    (target: EventTarget | null): TargetItem | null => {
      const el = (target as HTMLElement | null)?.closest<HTMLElement>('[data-file-path]')
      if (!el) return null
      const path = el.dataset.filePath ?? ''
      const isDir = el.dataset.isDir === 'true'
      const file = pathToFile.get(path)
      return file ? { path, isDir, file } : null
    },
    [pathToFile],
  )
}

type GetTargetItem = (target: EventTarget | null) => TargetItem | null

function useItemPointer(
  o: TreeContainerEventsOptions,
  getTargetItem: GetTargetItem,
  toggleDirectory: (path: string) => void,
) {
  const { rootFolderPath, setFocusedPath, updateActivePath, onFileSelect, onRenamePath } = o
  const { handleContextMenu } = o

  const onClick = useCallback(
    (e: React.MouseEvent) => {
      const t = getTargetItem(e.target)
      e.preventDefault()
      e.stopPropagation()
      const handling = { setFocusedPath, updateActivePath, toggleDirectory, onFileSelect }
      if (!t) return clearFocus(handling)
      activateItem(t, handling)
    },
    [getTargetItem, onFileSelect, setFocusedPath, toggleDirectory, updateActivePath],
  )

  const onDoubleClick = useCallback(
    (e: React.MouseEvent) => {
      const t = getTargetItem(e.target)
      if (!t) return
      e.preventDefault()
      e.stopPropagation()
      setFocusedPath(t.path)
      onRenamePath?.(t.path)
    },
    [getTargetItem, onRenamePath, setFocusedPath],
  )

  const onContextMenu = useCallback(
    (e: React.MouseEvent) => {
      const t = getTargetItem(e.target)
      if (t) return handleContextMenu(e, t.path, t.isDir)
      if (rootFolderPath) handleContextMenu(e, rootFolderPath, true)
    },
    [getTargetItem, handleContextMenu, rootFolderPath],
  )

  return { onClick, onDoubleClick, onContextMenu }
}

function useDragTracking(o: TreeContainerEventsOptions, getTargetItem: GetTargetItem) {
  const { isDragging, startDrag } = o
  const mouseDownInfoRef = useRef<MouseDownInfo | null>(null)

  const onMouseDown = useCallback(
    (e: React.MouseEvent) => {
      if (e.button !== 0) return
      const t = getTargetItem(e.target)
      if (t) mouseDownInfoRef.current = { x: e.clientX, y: e.clientY, file: t.file }
    },
    [getTargetItem],
  )

  const onMouseMove = useCallback(
    (e: React.MouseEvent) => {
      const info = mouseDownInfoRef.current
      if (!info || isDragging) return
      if (!exceedsDragThreshold(e, info)) return
      startDrag(e, info.file)
      mouseDownInfoRef.current = null
    },
    [isDragging, startDrag],
  )

  const clearMouseDown = useCallback(() => {
    mouseDownInfoRef.current = null
  }, [])

  return { onMouseDown, onMouseMove, onMouseUp: clearMouseDown, onMouseLeave: clearMouseDown }
}

function useTreeKeyboard(
  o: TreeContainerEventsOptions,
  focusRow: (index: number) => void,
  toggleDirectory: (path: string) => void,
) {
  const { workspaceId, containerRef, visibleRows, keyboardPath } = o
  const { onFileOpen, onRenamePath, onRefreshDirectory, openSearch, closeContextMenu } = o

  const keyboard = useMemo<TreeKeyboard>(
    () => ({
      workspaceId,
      containerRef,
      visibleRows,
      keyboardPath,
      focusRow,
      toggleDirectory,
      onFileOpen,
      onRenamePath,
      onRefreshDirectory,
      openSearch,
      closeContextMenu,
    }),
    [
      closeContextMenu,
      containerRef,
      focusRow,
      keyboardPath,
      onFileOpen,
      onRefreshDirectory,
      onRenamePath,
      openSearch,
      toggleDirectory,
      visibleRows,
      workspaceId,
    ],
  )

  return useCallback((e: React.KeyboardEvent) => handleTreeKeyDown(e, keyboard), [keyboard])
}

export function useTreeContainerEvents(o: TreeContainerEventsOptions) {
  const { visibleRows, rowVirtualizer, setFocusedPath, onFileSelect } = o
  const getTargetItem = useTargetItem(visibleRows)

  const toggleDirectory = useCallback(
    (path: string) => void Promise.resolve(onFileSelect(path, true)),
    [onFileSelect],
  )

  const focusRow = useCallback(
    (index: number) => {
      const path = visibleRows[index]?.file.path
      if (!path) return
      setFocusedPath(path)
      rowVirtualizer.scrollToIndex(index)
    },
    [rowVirtualizer, setFocusedPath, visibleRows],
  )

  const onKeyDown = useTreeKeyboard(o, focusRow, toggleDirectory)

  return {
    ...useItemPointer(o, getTargetItem, toggleDirectory),
    ...useDragTracking(o, getTargetItem),
    onKeyDown,
  }
}
