import { anyModeAllowed } from '@/components/tree-dnd/policy/drop-core'
import {
  cycleSafeAllowedModes,
  hitTest,
  rowDom,
} from '@/components/sidebar/drag/sidebar-drag-hover'
import type { DragRow } from '@/components/sidebar/row/drag/drag-row'
import type { DropHandlers } from '@/components/sidebar/drop/drop-handlers'
import type { RowDropTarget } from '@/components/sidebar/row/drag/row-drop-target'
import { toast } from '@/features/window/stores/notice/toast-store'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'

type ResolvedRow = Pick<RowDropTarget, 'id' | 'mode'> & { inRecents?: boolean }

function rowDropTarget(row: ResolvedRow): RowDropTarget {
  return { id: row.id, mode: row.mode, inRecents: Boolean(row.inRecents) }
}

function firstRowAt(x: number, y: number): DragRow | null {
  for (const el of document.elementsFromPoint(x, y)) {
    const row = rowDom.read(el)
    if (row) return row
  }
  return null
}

function toastRefusal(subjects: readonly SidebarRow[], x: number, y: number): void {
  const row = firstRowAt(x, y)
  if (!row) return
  const droppedOnItself = subjects.some((s) => s.id === row.id)
  const refused = !droppedOnItself && !anyModeAllowed(cycleSafeAllowedModes(subjects, row))
  if (refused) toast.error(`Can't move ${subjects[0]?.label || 'this row'} there`)
}

export function commitRowDrop(
  subjects: readonly SidebarRow[],
  target: RowDropTarget,
  handlers: DropHandlers,
): void {
  const row = handlers.subjectsFor(target.id).find((r) => r.id === target.id)
  if (row) handlers.onDrop([...subjects], row, target.mode, target.inRecents)
}

export function dispatchDrop(
  subjects: readonly SidebarRow[],
  x: number,
  y: number,
  handlers: DropHandlers,
): void {
  const hit = hitTest(x, y, subjects)
  if (hit?.kind === 'pane') return handlers.onPaneDrop([...subjects], hit.paneId, hit.zone)
  if (hit?.kind === 'row') return commitRowDrop(subjects, rowDropTarget(hit.row), handlers)
  toastRefusal(subjects, x, y)
}
