import type * as React from 'react'

import type { TableResizeDragState } from './state/table-resize-drag-state'
import type { TableResizeEnv } from './state/table-resize-env'
import type { TableResizeStartOptions } from './table-resize-start-options'
import { TABLE_BOTTOM, columnWidthAt, pointerPosition } from './table-resize-apply'

export type TableResizeSession = {
  activeHandleKey: string | null
  activeRow: HTMLTableRowElement | null
  cleanup: VoidFunction | null
  dragState: TableResizeDragState | null
  previewHandleKey: string | null
}

export function createTableResizeSession(): TableResizeSession {
  return {
    activeHandleKey: null,
    activeRow: null,
    cleanup: null,
    dragState: null,
    previewHandleKey: null,
  }
}

function claimRow(session: TableResizeSession, row: HTMLTableRowElement | null) {
  if (session.activeRow && session.activeRow !== row) delete session.activeRow.dataset.tableResizing

  session.activeRow = row

  if (row) row.dataset.tableResizing = 'true'
}

function releaseRow(session: TableResizeSession) {
  if (!session.activeRow) return

  delete session.activeRow.dataset.tableResizing
  session.activeRow = null
}

export function resetTableResizeSession(session: TableResizeSession) {
  session.cleanup?.()
  session.cleanup = null
  session.activeHandleKey = null
  session.previewHandleKey = null
  session.dragState = null
  releaseRow(session)
}

type DragGeometry = { marginLeft: number; table: HTMLTableElement | null }
type DragPointer = { event: React.PointerEvent<HTMLDivElement>; options: TableResizeStartOptions }

export function beginTableResizeDrag(
  session: TableResizeSession,
  env: TableResizeEnv,
  geometry: DragGeometry,
  pointer: DragPointer,
) {
  const { event, options } = pointer
  const { colIndex, direction, handleKey, rowIndex } = options
  const row = geometry.table?.rows.item(rowIndex) ?? null
  const rowHeight = row?.getBoundingClientRect().height ?? 0

  session.dragState = {
    colIndex,
    direction,
    initialPosition: pointerPosition(direction, event),
    initialSize: direction === TABLE_BOTTOM ? rowHeight : columnWidthAt(env, colIndex),
    marginLeft: geometry.marginLeft,
    rowIndex,
  }
  session.activeHandleKey = handleKey
  session.previewHandleKey = null
  claimRow(session, row)
  session.cleanup?.()
}

export function listenForPointer(
  onMove: (event: PointerEvent) => void,
  onEnd: (event: PointerEvent) => void,
) {
  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', onEnd)
  window.addEventListener('pointercancel', onEnd)

  return () => {
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onEnd)
    window.removeEventListener('pointercancel', onEnd)
  }
}
