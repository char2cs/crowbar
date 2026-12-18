import { useCallback, useState, type RefObject } from 'react'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useDragStore } from '@/features/panes/stores/drag-store'
import { openDocumentsAtPaths } from '@/features/editor/documents/open/open-document'
import { useTauriFileDrop } from '@/features/file-system/lib/tauri-file-drop'
import { isTauri } from '@/lib/native/tauri-runtime'
import { ensureBufferInPaneDropTarget } from '@/features/panes/lib/layout/pane-drop-actions'
import type { PaneDropZone } from '@/features/panes/types/drop/pane-drop-zone'

const TAB_DATA = 'application/tab-data'
const CENTER = 'center'

interface TabDragPayload {
  bufferId?: string
  paneId?: string
}

function readTabPayload(e: React.DragEvent): TabDragPayload | null {
  const raw = e.dataTransfer.getData(TAB_DATA)
  if (!raw) return null
  try {
    return JSON.parse(raw) as TabDragPayload
  } catch {
    return null
  }
}

function isAcceptedDrag(types: readonly string[]): boolean {
  const hasFiles = types.includes('Files') && isTauri()
  return (
    types.includes(TAB_DATA) ||
    types.includes('text/plain') ||
    hasFiles ||
    !!useDragStore.getState().file
  )
}

function leftContainer(e: React.DragEvent): boolean {
  const relatedTarget = e.relatedTarget as HTMLElement | null
  return !relatedTarget || !(e.currentTarget as HTMLElement).contains(relatedTarget)
}

function dropTabOnZone(paneId: string, zone: NonNullable<PaneDropZone>, e: React.DragEvent): void {
  const tab = readTabPayload(e)
  if (!tab) return
  const { bufferId } = tab
  const fromOtherPane = !!tab.paneId && tab.paneId !== paneId
  if (!bufferId || fromOtherPane) return
  const actions = windowPaneStore.getState().paneActions
  if (zone !== CENTER) {
    actions.activateEditorTabInPane(paneId, bufferId)
    return
  }
  ensureBufferInPaneDropTarget(bufferId, { paneId, zone: CENTER })
  const buffer = windowPaneStore.getState().buffers.find((b) => b.id === bufferId)
  if (buffer) actions.addEditorTabToPane(paneId, buffer)
}

function useDragOverState() {
  const [isDragOver, setIsDragOver] = useState(false)
  const [isTabDragOver, setIsTabDragOver] = useState(false)

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    const types = e.dataTransfer.types
    if (!isAcceptedDrag(types)) return
    e.dataTransfer.dropEffect = 'move'
    setIsDragOver(true)
    if (types.includes(TAB_DATA)) setIsTabDragOver(true)
  }, [])

  const clear = useCallback(() => {
    setIsDragOver(false)
    setIsTabDragOver(false)
  }, [])

  const handleDragLeave = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault()
      e.stopPropagation()
      if (leftContainer(e)) clear()
    },
    [clear],
  )

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault()
      e.stopPropagation()
      clear()
    },
    [clear],
  )

  return { isDragOver, isTabDragOver, clear, handleDragOver, handleDragLeave, handleDrop }
}

export function usePaneDropHandlers(paneId: string, containerRef: RefObject<HTMLElement | null>) {
  const { clear, ...dragOver } = useDragOverState()
  const internalHoverZone = useDragStore((s): PaneDropZone =>
    s.hover.paneId === paneId ? s.hover.zone : null,
  )

  const handleSplitDrop = useCallback(
    (zone: PaneDropZone, e: React.DragEvent) => {
      clear()
      if (zone) dropTabOnZone(paneId, zone, e)
    },
    [paneId, clear],
  )

  const handleTauriFileDrop = useCallback(
    (paths: string[]) => openDocumentsAtPaths(paths, paneId),
    [paneId],
  )
  useTauriFileDrop(containerRef, handleTauriFileDrop)

  return { ...dragOver, internalHoverZone, handleSplitDrop }
}
