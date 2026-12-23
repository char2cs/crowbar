import { useCallback, useEffect, useRef, useState } from 'react'
import type { PointerEvent } from 'react'
import type { GhostRows } from '@/components/layout/drag-ghost/ghost-rows'
import type { SidebarPaneHit } from '@/components/sidebar/pane-hit/sidebar-pane-hit'
import { SidebarDragSession } from '@/components/sidebar/drag-session/sidebar-drag-session'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { SidebarDrag } from './sidebar-drag'
import type { UseSidebarDragOptions } from '../drag/use-sidebar-drag-options'

const NO_IDS: ReadonlySet<string> = new Set<string>()

export function useSidebarDrag(options: UseSidebarDragOptions): SidebarDrag {
  const [dragging, setDragging] = useState(false)
  const [draggingIds, setDraggingIds] = useState<ReadonlySet<string>>(NO_IDS)
  const [nestTargetId, setNestTargetId] = useState<string | null>(null)
  const [paneHit, setPaneHit] = useState<SidebarPaneHit | null>(null)
  const [ghostRows, setGhostRows] = useState<GhostRows | null>(null)
  const optionsRef = useRef(options)
  optionsRef.current = options
  const [session] = useState(
    () =>
      new SidebarDragSession(optionsRef, {
        startDragging: () => setDragging(true),
        stopDragging: () => setDragging(false),
        setDraggingIds,
        setNestTargetId,
        setPaneHit,
        setGhostRows,
      }),
  )

  useEffect(() => session.attach(), [session])
  const onPointerDownDrag = useCallback(
    (row: SidebarRow, e: PointerEvent) => session.pointerDown(row, e),
    [session],
  )

  return {
    dragging,
    draggingIds,
    nestTargetId,
    paneHit,
    ghostRows,
    ghostRef: session.ghostRef,
    ghostOrigin: session.ghostOrigin,
    attachDropLine: session.attachDropLine,
    onPointerDownDrag,
    dragProps: session.dragProps,
  }
}
