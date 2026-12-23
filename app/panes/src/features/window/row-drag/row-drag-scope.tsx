import type { ReactNode } from 'react'
import { DndContext, DragOverlay, TouchSensor, useSensor, useSensors } from '@dnd-kit/core'
import type { TreeDropTargets } from '@/components/sidebar/drop/tree-drop-targets'
import { DragContext } from '@/features/window/row-drag/draggable-row'
import { useRowDrag } from '@/features/window/row-drag/use-row-drag'

const HOLD = { delay: 250, tolerance: 6 }

interface RowDragScopeProps {
  drop: TreeDropTargets | null
  onMenu: (rowId: string, node: HTMLElement) => void
  overlay: (rowId: string) => ReactNode
  children: ReactNode
}

export function RowDragScope({ drop, overlay, onMenu, children }: RowDragScopeProps) {
  const sensors = useSensors(useSensor(TouchSensor, { activationConstraint: HOLD }))
  const { state, lifted, handlers } = useRowDrag(drop, onMenu)
  return (
    <DndContext sensors={sensors} {...handlers}>
      <DragContext value={state}>{children}</DragContext>
      <DragOverlay dropAnimation={null}>
        {lifted && (
          <div
            data-drag-overlay=""
            className="control-surface rounded-lg shadow-md shadow-black/15 outline outline-1 inset-shadow-[0_1px_var(--elevated-highlight)]"
          >
            {overlay(lifted)}
          </div>
        )}
      </DragOverlay>
    </DndContext>
  )
}
