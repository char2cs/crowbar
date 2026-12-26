'use client'

import * as React from 'react'

import type { TableResizeDirection } from './state/table-resize-direction'
import { useTableResizeContext } from './use-table-resize-controller'

type HandleSpec = {
  direction: TableResizeDirection
  className: string
}

type TableCellResizeControlsProps = {
  colIndex: number
  rowIndex: number
}

const RIGHT_HANDLE: HandleSpec = {
  direction: 'right',
  className:
    '-top-2 -right-1 pointer-events-auto absolute z-40 h-[calc(100%_+_8px)] w-2 cursor-col-resize touch-none',
}
const BOTTOM_HANDLE: HandleSpec = {
  direction: 'bottom',
  className:
    '-bottom-1 pointer-events-auto absolute left-0 z-40 h-2 w-full cursor-row-resize touch-none',
}
const LEFT_HANDLE: HandleSpec = {
  direction: 'left',
  className:
    '-left-1 pointer-events-auto absolute top-0 z-40 h-full w-2 cursor-col-resize touch-none',
}

function ResizeHandle({
  colIndex,
  rowIndex,
  spec,
}: TableCellResizeControlsProps & { spec: HandleSpec }) {
  const { clearResizePreview, setResizePreview, startResize } = useTableResizeContext()
  const { direction } = spec
  const handleKey = `${direction}:${rowIndex}:${colIndex}`
  const options = { colIndex, direction, handleKey, rowIndex }

  return (
    <div
      className={spec.className}
      onPointerEnter={(event) => setResizePreview(event, options)}
      onPointerLeave={() => clearResizePreview(handleKey)}
      onPointerDown={(event) => startResize(event, options)}
    />
  )
}

export const TableCellResizeControls = React.memo(function TableCellResizeControls({
  colIndex,
  rowIndex,
}: TableCellResizeControlsProps) {
  const { disableMarginLeft } = useTableResizeContext()
  const isLeftHandle = colIndex === 0 && !disableMarginLeft
  const position = { colIndex, rowIndex }

  return (
    <div
      className="group/resize pointer-events-none absolute inset-0 z-30 select-none"
      contentEditable={false}
      suppressContentEditableWarning={true}
    >
      <ResizeHandle {...position} spec={RIGHT_HANDLE} />
      <ResizeHandle {...position} spec={BOTTOM_HANDLE} />
      {isLeftHandle && <ResizeHandle {...position} spec={LEFT_HANDLE} />}
    </div>
  )
})

TableCellResizeControls.displayName = 'TableCellResizeControls'
