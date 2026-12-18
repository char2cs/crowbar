import * as React from 'react'

import { setTableColSize, setTableMarginLeft, setTableRowSize } from '@platejs/table'
import {
  TablePlugin,
  useOverrideColSize,
  useOverrideMarginLeft,
  useOverrideRowSize,
  useTableColSizes,
} from '@platejs/table/react'
import { useEditorPlugin } from 'platejs/react'
import type { PlateEditor } from 'platejs/react'

import {
  TABLE_BOTTOM,
  TABLE_DEFAULT_COLUMN_WIDTH,
  columnBoundaryOffset,
  columnWidthAt,
  commitTableResize,
  previewTableResize,
} from './table-resize-apply'
import type { TableResizeDirection } from './state/table-resize-direction'
import type { TableResizeEnv } from './state/table-resize-env'
import {
  beginTableResizeDrag,
  createTableResizeSession,
  listenForPointer,
  resetTableResizeSession,
} from './table-resize-session'
import type { TableResizeSession } from './table-resize-session'
import type { TableResizeStartOptions } from './table-resize-start-options'
import { useResizeIndicator } from './use-resize-indicator'

const DEFER_COMMIT_MS = 0
const LEFT = 'left'

export const TableResizeContext = React.createContext<ReturnType<
  typeof useTableResizeController
> | null>(null)

export function useTableResizeContext() {
  const context = React.useContext(TableResizeContext)

  if (!context) throw new Error('TableResizeContext is missing')

  return context
}

type ResizeControllerProps = {
  deferColumnResize: boolean
  dragIndicatorRef: React.RefObject<HTMLDivElement | null>
  hoverIndicatorRef: React.RefObject<HTMLDivElement | null>
  marginLeft: number
  controlColumnWidth: number
  tablePath: number[]
  tableRef: React.RefObject<HTMLTableElement | null>
  wrapperRef: React.RefObject<HTMLDivElement | null>
}

type Overrides = ReturnType<typeof useTableOverrides>
type CommitContext = { editor: PlateEditor; override: Overrides; tablePath: number[] }

function useLatestRef<T>(value: T) {
  const ref = React.useRef(value)

  React.useEffect(() => {
    ref.current = value
  }, [value])

  return ref
}

function useEffectiveColSizes() {
  const colSizes = useTableColSizes({ disableOverrides: true })
  const effective = React.useMemo(
    () => colSizes.map((colSize) => colSize || TABLE_DEFAULT_COLUMN_WIDTH),
    [colSizes],
  )

  return useLatestRef(effective)
}

function useTableOverrides() {
  const colSize = useOverrideColSize()
  const marginLeft = useOverrideMarginLeft()
  const rowSize = useOverrideRowSize()

  return React.useMemo(() => ({ colSize, marginLeft, rowSize }), [colSize, marginLeft, rowSize])
}

function commitColSize(ctx: CommitContext, colIndex: number, width: number) {
  setTableColSize(ctx.editor, { colIndex, width }, { at: ctx.tablePath })
  setTimeout(() => ctx.override.colSize(colIndex, null), DEFER_COMMIT_MS)
}

function commitMarginLeft(ctx: CommitContext, marginLeft: number) {
  setTableMarginLeft(ctx.editor, { marginLeft }, { at: ctx.tablePath })
  setTimeout(() => ctx.override.marginLeft(null), DEFER_COMMIT_MS)
}

function commitRowSize(ctx: CommitContext, rowIndex: number, height: number) {
  setTableRowSize(ctx.editor, { height, rowIndex }, { at: ctx.tablePath })
  setTimeout(() => ctx.override.rowSize(rowIndex, null), DEFER_COMMIT_MS)
}

function commitsFor(ctx: CommitContext) {
  return {
    colSize: (colIndex: number, width: number) => commitColSize(ctx, colIndex, width),
    marginLeft: (marginLeft: number) => commitMarginLeft(ctx, marginLeft),
    rowSize: (rowIndex: number, height: number) => commitRowSize(ctx, rowIndex, height),
  }
}

function useTableCommits(tablePath: number[], override: Overrides) {
  const { editor } = useEditorPlugin(TablePlugin)

  return React.useMemo(
    () => commitsFor({ editor, override, tablePath }),
    [editor, override, tablePath],
  )
}

function freezeRows(table: HTMLTableElement, setRowSize: Overrides['rowSize']) {
  const rows = Array.from(table.rows, (row, rowIndex) => ({
    height: row.getBoundingClientRect().height,
    rowIndex,
  }))
  const measured = rows.filter((row) => row.height)

  measured.forEach((row) => setRowSize(row.rowIndex, row.height))

  return measured.map((row) => row.rowIndex)
}

function useFrozenRowHeights(props: ResizeControllerProps, override: Overrides) {
  const { deferColumnResize, tableRef } = props
  const frozenRef = React.useRef<number[] | null>(null)
  const clear = React.useCallback(() => {
    frozenRef.current?.forEach((rowIndex) => override.rowSize(rowIndex, null))
    frozenRef.current = null
  }, [override])
  const freeze = React.useCallback(() => {
    const table = tableRef.current

    if (!table || deferColumnResize) return

    clear()
    frozenRef.current = freezeRows(table, override.rowSize)
  }, [clear, deferColumnResize, override, tableRef])

  return React.useMemo(() => ({ clear, freeze }), [clear, freeze])
}

function showHandleIndicator(
  env: TableResizeEnv,
  wrapper: HTMLDivElement | null,
  direction: TableResizeDirection,
  event: React.PointerEvent<HTMLDivElement>,
) {
  if (direction === TABLE_BOTTOM || !wrapper) return

  const handleRect = event.currentTarget.getBoundingClientRect()
  const wrapperRect = wrapper.getBoundingClientRect()

  env.hoverIndicator.showAt(handleRect.left - wrapperRect.left + handleRect.width / 2)
}

function showStartIndicator(
  env: TableResizeEnv,
  wrapper: HTMLDivElement | null,
  event: React.PointerEvent<HTMLDivElement>,
  options: TableResizeStartOptions,
) {
  const { colIndex, direction } = options

  if (!env.deferColumnResize || direction === TABLE_BOTTOM) {
    showHandleIndicator(env, wrapper, direction, event)
    return
  }

  const boundary = columnBoundaryOffset(env, colIndex, columnWidthAt(env, colIndex))

  env.hoverIndicator.hide()
  env.deferredIndicator.showAt(direction === LEFT ? env.controlColumnWidth : boundary)
}

function useResizeEnv(props: ResizeControllerProps) {
  const { controlColumnWidth, deferColumnResize, dragIndicatorRef, hoverIndicatorRef } = props
  const { getOptions } = useEditorPlugin(TablePlugin)
  const { minColumnWidth = 0 } = getOptions()
  const colSizes = useEffectiveColSizes()
  const deferredIndicator = useResizeIndicator(dragIndicatorRef)
  const hoverIndicator = useResizeIndicator(hoverIndicatorRef)
  const override = useTableOverrides()
  const commit = useTableCommits(props.tablePath, override)

  return React.useMemo<TableResizeEnv>(
    () => ({
      colSizes,
      commit,
      controlColumnWidth,
      deferColumnResize,
      deferredIndicator,
      hoverIndicator,
      minColumnWidth,
      override,
    }),
    [
      colSizes,
      commit,
      controlColumnWidth,
      deferColumnResize,
      deferredIndicator,
      hoverIndicator,
      minColumnWidth,
      override,
    ],
  )
}

function useResizePreview(
  session: React.RefObject<TableResizeSession>,
  env: TableResizeEnv,
  wrapperRef: React.RefObject<HTMLDivElement | null>,
) {
  const setResizePreview = React.useCallback(
    (event: React.PointerEvent<HTMLDivElement>, options: TableResizeStartOptions) => {
      if (session.current.activeHandleKey) return

      session.current.previewHandleKey = options.handleKey
      showHandleIndicator(env, wrapperRef.current, options.direction, event)
    },
    [env, session, wrapperRef],
  )
  const clearResizePreview = React.useCallback(
    (handleKey: string) => {
      if (session.current.activeHandleKey) return
      if (session.current.previewHandleKey !== handleKey) return

      session.current.previewHandleKey = null
      env.hoverIndicator.hide()
    },
    [env, session],
  )

  return { clearResizePreview, setResizePreview }
}

function useStopResize(
  session: React.RefObject<TableResizeSession>,
  env: TableResizeEnv,
  clearFrozenRows: VoidFunction,
) {
  const stopResize = React.useCallback(() => {
    resetTableResizeSession(session.current)
    env.deferredIndicator.hide()
    env.hoverIndicator.hide()
    clearFrozenRows()
  }, [clearFrozenRows, env, session])

  React.useEffect(() => stopResize, [stopResize])

  return stopResize
}

function useResizeListeners(
  session: React.RefObject<TableResizeSession>,
  env: TableResizeEnv,
  frozen: ReturnType<typeof useFrozenRowHeights>,
) {
  const stopResize = useStopResize(session, env, frozen.clear)
  const moveResize = React.useCallback(
    (event: PointerEvent) => {
      const drag = session.current.dragState

      if (drag) previewTableResize(env, drag, event)
    },
    [env, session],
  )
  const finishResize = React.useCallback(
    (event: PointerEvent) => {
      const drag = session.current.dragState

      if (drag) commitTableResize(env, drag, event)

      stopResize()
    },
    [env, session, stopResize],
  )

  return React.useCallback(
    () => listenForPointer(moveResize, finishResize),
    [finishResize, moveResize],
  )
}

function useStartResize(
  session: React.RefObject<TableResizeSession>,
  env: TableResizeEnv,
  props: ResizeControllerProps,
) {
  const { marginLeft, tableRef, wrapperRef } = props
  const frozen = useFrozenRowHeights(props, env.override)
  const marginLeftRef = useLatestRef(marginLeft)
  const listen = useResizeListeners(session, env, frozen)

  return React.useCallback(
    (event: React.PointerEvent<HTMLDivElement>, options: TableResizeStartOptions) => {
      const geometry = { marginLeft: marginLeftRef.current, table: tableRef.current }

      beginTableResizeDrag(session.current, env, geometry, { event, options })

      if (options.direction !== TABLE_BOTTOM) frozen.freeze()

      session.current.cleanup = listen()
      showStartIndicator(env, wrapperRef.current, event, options)
      event.preventDefault()
      event.stopPropagation()
    },
    [env, frozen, listen, marginLeftRef, session, tableRef, wrapperRef],
  )
}

export function useTableResizeController(props: ResizeControllerProps) {
  const { getOptions } = useEditorPlugin(TablePlugin)
  const { disableMarginLeft = false } = getOptions()
  const env = useResizeEnv(props)
  const [session] = React.useState(() => ({ current: createTableResizeSession() }))
  const { clearResizePreview, setResizePreview } = useResizePreview(session, env, props.wrapperRef)
  const startResize = useStartResize(session, env, props)

  return React.useMemo(
    () => ({ clearResizePreview, disableMarginLeft, setResizePreview, startResize }),
    [clearResizePreview, disableMarginLeft, setResizePreview, startResize],
  )
}
