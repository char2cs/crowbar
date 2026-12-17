import type { TableResizeDirection } from './table-resize-direction'

export type TableResizeStartOptions = {
  colIndex: number
  direction: TableResizeDirection
  handleKey: string
  rowIndex: number
}
