import type * as React from 'react'

type IndicatorControls = {
  hide(): void
  showAt(offset: number): void
}

type SizeSetter = {
  colSize(colIndex: number, width: number | null): void
  marginLeft(marginLeft: number | null): void
  rowSize(rowIndex: number, height: number | null): void
}

type SizeCommitter = {
  colSize(colIndex: number, width: number): void
  marginLeft(marginLeft: number): void
  rowSize(rowIndex: number, height: number): void
}

export type TableResizeEnv = {
  colSizes: React.RefObject<number[]>
  commit: SizeCommitter
  controlColumnWidth: number
  deferColumnResize: boolean
  deferredIndicator: IndicatorControls
  hoverIndicator: IndicatorControls
  minColumnWidth: number
  override: SizeSetter
}
