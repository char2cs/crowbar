'use client'

import * as React from 'react'

import { BlockSelectionPlugin, useBlockSelected } from '@platejs/selection/react'
import { getTableColumnCount } from '@platejs/table'
import {
  TableProvider,
  useTableColSizes,
  useTableElement,
  useTableSelectionDom,
} from '@platejs/table/react'
import { type TTableElement, KEYS } from 'platejs'
import {
  type PlateElementProps,
  PlateElement,
  useElementSelector,
  usePluginOption,
  useReadOnly,
  withHOC,
} from 'platejs/react'

import { cn } from '@/lib/styling/class-names'

import { blockSelectionVariants } from '../block/block-selection'
import { TableFloatingToolbar } from './toolbar/table-floating-toolbar'
import { TABLE_DEFAULT_COLUMN_WIDTH } from './resize/table-resize-apply'
import { TableResizeContext, useTableResizeController } from './resize/use-table-resize-controller'

const TABLE_CONTROL_COLUMN_WIDTH = 8
const TABLE_DEFERRED_COLUMN_RESIZE_CELL_COUNT = 1200
const SELECTING = 'data-[table-selecting=true]'
const TABLE_CLASS = cn(
  'mr-0 ml-px table h-px table-fixed border-collapse',
  `${SELECTING}:[&_*::selection]:!bg-transparent`,
  `${SELECTING}:[&_*::selection]:!text-inherit`,
  `${SELECTING}:[&_*::-moz-selection]:!bg-transparent`,
  `${SELECTING}:[&_*::-moz-selection]:!text-inherit`,
  `${SELECTING}:[&_*]:!caret-transparent`,
)
const INDICATOR_CLASS = '-translate-x-[1.5px] pointer-events-none absolute inset-y-0 hidden w-[3px]'

function useResolvedColSizes(element: TTableElement) {
  const colSizes = useTableColSizes()

  return React.useMemo(() => {
    if (colSizes.length > 0) return colSizes.map((size) => size || TABLE_DEFAULT_COLUMN_WIDTH)

    return Array.from({ length: getTableColumnCount(element) }, () => TABLE_DEFAULT_COLUMN_WIDTH)
  }, [colSizes, element])
}

function columnVariables(colSizes: number[]) {
  if (colSizes.length === 0) return undefined

  const entries = colSizes.map((size, index) => [`--table-col-${index}`, `${size}px`])

  return Object.fromEntries(entries) as React.CSSProperties
}

function fixedWidth(width: number): React.CSSProperties {
  return { maxWidth: width, minWidth: width, width }
}

type ColumnGroupProps = { colSizes: number[]; hasControls: boolean }

function ColumnGroup({ colSizes, hasControls }: ColumnGroupProps) {
  if (colSizes.length === 0) return null

  return (
    <colgroup>
      {hasControls && <col style={fixedWidth(TABLE_CONTROL_COLUMN_WIDTH)} />}
      {colSizes.map((size, index) => (
        <col key={index} style={fixedWidth(size)} />
      ))}
    </colgroup>
  )
}

function useTableElementState(props: PlateElementProps<TTableElement>) {
  const readOnly = useReadOnly()
  const isSelectionAreaVisible = usePluginOption(BlockSelectionPlugin, 'isSelectionAreaVisible')
  const hasControls = !readOnly && !isSelectionAreaVisible
  const { marginLeft, props: tableProps } = useTableElement()
  const colSizes = useTableColSizes()
  const controlColumnWidth = hasControls ? TABLE_CONTROL_COLUMN_WIDTH : 0
  const deferColumnResize =
    colSizes.length * props.element.children.length > TABLE_DEFERRED_COLUMN_RESIZE_CELL_COUNT

  return { controlColumnWidth, deferColumnResize, hasControls, marginLeft, readOnly, tableProps }
}

type TableBodyProps = {
  children: React.ReactNode
  colSizes: number[]
  controlColumnWidth: number
  hasControls: boolean
  isSelectingTable: boolean
  tableProps: React.HTMLAttributes<HTMLTableElement>
  refs: ResizeRefs
}

type ResizeRefs = {
  dragIndicatorRef: React.RefObject<HTMLDivElement | null>
  hoverIndicatorRef: React.RefObject<HTMLDivElement | null>
  tableRef: React.RefObject<HTMLTableElement | null>
  wrapperRef: React.RefObject<HTMLDivElement | null>
}

function TableBody(props: TableBodyProps) {
  const { colSizes, controlColumnWidth, hasControls, refs, tableProps } = props
  const tableWidth = colSizes.reduce((total, size) => total + size, controlColumnWidth)

  return (
    <div
      ref={refs.wrapperRef}
      className="group/table relative w-fit"
      style={columnVariables(colSizes)}
    >
      <div
        ref={refs.dragIndicatorRef}
        className={cn(INDICATOR_CLASS, 'z-36 bg-ring/70')}
        contentEditable={false}
      />
      <div
        ref={refs.hoverIndicatorRef}
        className={cn(INDICATOR_CLASS, 'z-35 bg-ring/80')}
        contentEditable={false}
      />
      <table
        ref={refs.tableRef}
        className={TABLE_CLASS}
        style={{ width: tableWidth }}
        {...tableProps}
      >
        <ColumnGroup colSizes={colSizes} hasControls={hasControls} />
        <tbody className="min-w-full">{props.children}</tbody>
      </table>

      {props.isSelectingTable && (
        <div className={blockSelectionVariants()} contentEditable={false} />
      )}
    </div>
  )
}

function useResizeRefs(): ResizeRefs {
  return {
    dragIndicatorRef: React.useRef<HTMLDivElement>(null),
    hoverIndicatorRef: React.useRef<HTMLDivElement>(null),
    tableRef: React.useRef<HTMLTableElement>(null),
    wrapperRef: React.useRef<HTMLDivElement>(null),
  }
}

function tableSurfaceClass({ hasControls }: { hasControls: boolean }) {
  return cn('overflow-x-auto py-5', hasControls && '-ml-2 *:data-[slot=block-selection]:left-2')
}

function TableSurface(props: PlateElementProps<TTableElement>) {
  const state = useTableElementState(props)
  const { controlColumnWidth, hasControls, marginLeft } = state
  const refs = useResizeRefs()
  const tablePath = useElementSelector(([, path]) => path, [], { key: KEYS.table })
  const colSizes = useResolvedColSizes(props.element)
  const isSelectingTable = useBlockSelected(props.element.id as string)
  const resizeController = useTableResizeController({
    controlColumnWidth,
    deferColumnResize: state.deferColumnResize,
    marginLeft,
    tablePath,
    ...refs,
  })

  useTableSelectionDom(refs.tableRef)

  return (
    <PlateElement
      {...props}
      className={tableSurfaceClass({ hasControls })}
      style={{ paddingLeft: marginLeft }}
    >
      <TableResizeContext.Provider value={resizeController}>
        <TableBody
          colSizes={colSizes}
          controlColumnWidth={controlColumnWidth}
          hasControls={hasControls}
          isSelectingTable={isSelectingTable}
          tableProps={state.tableProps}
          refs={refs}
        >
          {props.children}
        </TableBody>
      </TableResizeContext.Provider>
    </PlateElement>
  )
}

export const TableElement = withHOC(
  TableProvider,
  function TableElement(props: PlateElementProps<TTableElement>) {
    const readOnly = useReadOnly()
    const content = <TableSurface {...props} />

    if (readOnly) return content

    return <TableFloatingToolbar>{content}</TableFloatingToolbar>
  },
)
