import type { DragEndEvent, DragStartEvent } from '@dnd-kit/core'
import { useCallback, useState } from 'react'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

interface UseTabDragOptions {
  sortedBuffers: PaneContent[]
  onTabSelect: (buffer: PaneContent) => void
  onTabClick: (bufferId: string) => void
  onReorderBuffers: (oldIndex: number, newIndex: number) => void
}

function reorderIndices(buffers: PaneContent[], activeId: string, overId: string) {
  const oldIndex = buffers.findIndex((buffer) => buffer.id === activeId)
  const newIndex = buffers.findIndex((buffer) => buffer.id === overId)
  const moved = oldIndex !== -1 && newIndex !== -1 && oldIndex !== newIndex
  return moved ? { oldIndex, newIndex } : null
}

export function useTabDrag({
  sortedBuffers,
  onTabSelect,
  onTabClick,
  onReorderBuffers,
}: UseTabDragOptions) {
  const [draggedBufferId, setDraggedBufferId] = useState<string | null>(null)

  const draggedBuffer =
    draggedBufferId != null ? (sortedBuffers.find((b) => b.id === draggedBufferId) ?? null) : null

  const resetDrag = useCallback(() => setDraggedBufferId(null), [])

  const handleDragStart = useCallback(
    (event: DragStartEvent) => {
      const buffer = sortedBuffers.find((item) => item.id === String(event.active.id))
      if (!buffer) return
      setDraggedBufferId(buffer.id)
      onTabSelect(buffer)
    },
    [onTabSelect, sortedBuffers],
  )

  const handleDragEnd = useCallback(
    (event: DragEndEvent) => {
      const activeId = String(event.active.id)
      const dragged = sortedBuffers.find((buffer) => buffer.id === activeId)
      const move = event.over
        ? reorderIndices(sortedBuffers, activeId, String(event.over.id))
        : null
      if (move) onReorderBuffers(move.oldIndex, move.newIndex)
      if (move && dragged) onTabClick(dragged.id)
      resetDrag()
    },
    [onTabClick, onReorderBuffers, resetDrag, sortedBuffers],
  )

  return { draggedBufferId, draggedBuffer, handleDragStart, handleDragEnd, resetDrag }
}
