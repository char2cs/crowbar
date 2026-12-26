import type { TableResizeDirection } from './table-resize-direction'

export type TableResizeDragState = {
  colIndex: number
  direction: TableResizeDirection
  initialPosition: number
  initialSize: number
  marginLeft: number
  rowIndex: number
}
