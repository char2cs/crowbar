import { resizeLengthClampStatic } from '@platejs/resizable'
import { roundCellSizeToStep } from '@platejs/table/react'

import type { TableResizeDirection } from './state/table-resize-direction'
import type { TableResizeDragState } from './state/table-resize-drag-state'
import type { TableResizeEnv } from './state/table-resize-env'

export const TABLE_DEFAULT_COLUMN_WIDTH = 120
export const TABLE_BOTTOM = 'bottom'

function roundToStep(size: number) {
  return roundCellSizeToStep(size, undefined)
}

export function pointerPosition(
  direction: TableResizeDirection,
  event: { clientX: number; clientY: number },
) {
  return direction === TABLE_BOTTOM ? event.clientY : event.clientX
}

export function columnWidthAt(env: TableResizeEnv, colIndex: number) {
  return env.colSizes.current[colIndex] ?? TABLE_DEFAULT_COLUMN_WIDTH
}

export function columnBoundaryOffset(env: TableResizeEnv, colIndex: number, currentWidth: number) {
  const leading = env.colSizes.current.slice(0, colIndex).reduce((total, size) => total + size, 0)

  return env.controlColumnWidth + leading + currentWidth
}

function planLeft(env: TableResizeEnv, drag: TableResizeDragState, delta: number) {
  const initial = env.colSizes.current[drag.colIndex] ?? drag.initialSize
  const complement = (width: number) => initial + drag.marginLeft - width
  const clamped = resizeLengthClampStatic(drag.marginLeft + delta, {
    max: complement(env.minColumnWidth),
    min: 0,
  })
  const marginLeft = roundToStep(clamped)

  return { marginLeft, width: complement(marginLeft) }
}

function planRight(env: TableResizeEnv, drag: TableResizeDragState, delta: number) {
  const current = env.colSizes.current[drag.colIndex] ?? drag.initialSize
  const next = env.colSizes.current[drag.colIndex + 1]
  const complement = (width: number) => current + next - width
  const max = next ? complement(env.minColumnWidth) : undefined
  const width = roundToStep(
    resizeLengthClampStatic(current + delta, { max, min: env.minColumnWidth }),
  )

  return { nextWidth: next ? complement(width) : undefined, width }
}

function previewBottom(env: TableResizeEnv, drag: TableResizeDragState, delta: number) {
  env.override.rowSize(drag.rowIndex, roundToStep(drag.initialSize + delta))
}

function commitBottom(env: TableResizeEnv, drag: TableResizeDragState, delta: number) {
  env.commit.rowSize(drag.rowIndex, roundToStep(drag.initialSize + delta))
}

function showLiveIndicator(env: TableResizeEnv, offset: number) {
  const indicator = env.deferColumnResize ? env.deferredIndicator : env.hoverIndicator

  indicator.showAt(offset)
}

function previewLeft(env: TableResizeEnv, drag: TableResizeDragState, delta: number) {
  const { marginLeft, width } = planLeft(env, drag, delta)

  showLiveIndicator(env, env.controlColumnWidth + (marginLeft - drag.marginLeft))

  if (env.deferColumnResize) return

  env.override.marginLeft(marginLeft)
  env.override.colSize(drag.colIndex, width)
}

function commitLeft(env: TableResizeEnv, drag: TableResizeDragState, delta: number) {
  const { marginLeft, width } = planLeft(env, drag, delta)

  env.commit.marginLeft(marginLeft)
  env.commit.colSize(drag.colIndex, width)
}

function previewRight(env: TableResizeEnv, drag: TableResizeDragState, delta: number) {
  const { nextWidth, width } = planRight(env, drag, delta)

  showLiveIndicator(env, columnBoundaryOffset(env, drag.colIndex, width))

  if (env.deferColumnResize) return

  env.override.colSize(drag.colIndex, width)

  if (nextWidth !== undefined) env.override.colSize(drag.colIndex + 1, nextWidth)
}

function commitRight(env: TableResizeEnv, drag: TableResizeDragState, delta: number) {
  const { nextWidth, width } = planRight(env, drag, delta)

  env.commit.colSize(drag.colIndex, width)

  if (nextWidth !== undefined) env.commit.colSize(drag.colIndex + 1, nextWidth)
}

const PREVIEW_BY_DIRECTION = { bottom: previewBottom, left: previewLeft, right: previewRight }
const COMMIT_BY_DIRECTION = { bottom: commitBottom, left: commitLeft, right: commitRight }

function dragDelta(drag: TableResizeDragState, event: PointerEvent) {
  return pointerPosition(drag.direction, event) - drag.initialPosition
}

export function previewTableResize(
  env: TableResizeEnv,
  drag: TableResizeDragState,
  event: PointerEvent,
) {
  PREVIEW_BY_DIRECTION[drag.direction](env, drag, dragDelta(drag, event))
}

export function commitTableResize(
  env: TableResizeEnv,
  drag: TableResizeDragState,
  event: PointerEvent,
) {
  COMMIT_BY_DIRECTION[drag.direction](env, drag, dragDelta(drag, event))
}
