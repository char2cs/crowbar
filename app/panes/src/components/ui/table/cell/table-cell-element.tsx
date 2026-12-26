'use client'

import * as React from 'react'

import { BlockSelectionPlugin, useBlockSelected } from '@platejs/selection/react'
import { TablePlugin, useCellIndices, useTableCellBorders } from '@platejs/table/react'
import { type TTableCellElement, KEYS } from 'platejs'
import {
  type PlateElementProps,
  PlateElement,
  useEditorPlugin,
  useElementSelector,
  usePluginOption,
  useReadOnly,
} from 'platejs/react'

import { cn } from '@/lib/styling/class-names'

import { blockSelectionVariants } from '@/components/ui/block/block-selection'
import { TableCellResizeControls } from '../resize/table-cell-resize-controls'
import { TABLE_DEFAULT_COLUMN_WIDTH } from '../resize/table-resize-apply'

const CELL_BASE_CLASS = cn(
  'relative h-full overflow-visible border-none bg-background p-0',
  'before:size-full',
  'data-[table-cell-selected=true]:before:z-10',
  'data-[table-cell-selected=true]:before:bg-brand/5',
  "before:absolute before:box-border before:select-none before:content-['']",
)

type CellBorders = ReturnType<typeof useTableCellBorders>

function borderClass(borders: CellBorders) {
  return cn(
    borders.bottom?.size && 'before:border-b before:border-b-border',
    borders.right?.size && 'before:border-r before:border-r-border',
    borders.left?.size && 'before:border-l before:border-l-border',
    borders.top?.size && 'before:border-t before:border-t-border',
  )
}

function columnWidthExpression(col: number, colSpan: number) {
  const terms = Array.from(
    { length: colSpan },
    (_, offset) => `var(--table-col-${col + offset}, ${TABLE_DEFAULT_COLUMN_WIDTH}px)`,
  )

  return terms.length === 1 ? terms[0] : `calc(${terms.join(' + ')})`
}

function cellStyle(element: TTableCellElement, width: string) {
  return {
    '--cellBackground': element.background,
    maxWidth: width,
    minWidth: width,
  } as React.CSSProperties
}

function useTableCellPresentation(element: TTableCellElement) {
  const { api } = useEditorPlugin(TablePlugin)
  const borders = useTableCellBorders({ element })
  const { col, row } = useCellIndices()
  const colSpan = api.table.getColSpan(element)
  const rowSpan = api.table.getRowSpan(element)
  const width = React.useMemo(() => columnWidthExpression(col, colSpan), [col, colSpan])

  return {
    borders,
    colIndex: col + colSpan - 1,
    colSpan,
    rowIndex: row + rowSpan - 1,
    rowSpan,
    width,
  }
}

function useRowSelection() {
  const tableId = useElementSelector(([node]) => node.id as string, [], { key: KEYS.table })
  const rowId = useElementSelector(([node]) => node.id as string, [], { key: KEYS.tr })
  const isSelectingTable = useBlockSelected(tableId)
  const isSelectingRowOnly = useBlockSelected(rowId)

  return isSelectingRowOnly || isSelectingTable
}

type TableCellElementProps = PlateElementProps<TTableCellElement> & { isHeader?: boolean }

export function TableCellElement({ isHeader, ...props }: TableCellElementProps) {
  const readOnly = useReadOnly()
  const { element } = props
  const isSelectingRow = useRowSelection()
  const isSelectionAreaVisible = usePluginOption(BlockSelectionPlugin, 'isSelectionAreaVisible')
  const { borders, colIndex, colSpan, rowIndex, rowSpan, width } = useTableCellPresentation(element)
  const showControls = !readOnly && !isSelectionAreaVisible
  const className = cn(
    CELL_BASE_CLASS,
    element.background ? 'bg-(--cellBackground)' : 'bg-background',
    isHeader && 'text-left *:m-0',
    borderClass(borders),
  )
  const style = cellStyle(element, width)
  const attributes = { ...props.attributes, colSpan, 'data-table-cell-id': element.id, rowSpan }

  return (
    <PlateElement
      {...props}
      as={isHeader ? 'th' : 'td'}
      className={className}
      style={style}
      attributes={attributes}
    >
      <div
        className="relative z-20 box-border h-full px-3 py-2"
        style={rowSpan === 1 ? { minHeight: 'var(--tableRowMinHeight, 0px)' } : undefined}
      >
        {props.children}
      </div>

      {showControls && <TableCellResizeControls colIndex={colIndex} rowIndex={rowIndex} />}

      {isSelectingRow && <div className={blockSelectionVariants()} contentEditable={false} />}
    </PlateElement>
  )
}
