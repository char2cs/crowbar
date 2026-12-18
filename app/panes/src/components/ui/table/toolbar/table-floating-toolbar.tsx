'use client'

import * as React from 'react'

import { TablePlugin, useTableMergeState } from '@platejs/table/react'
import type { TTableElement } from 'platejs'
import {
  useEditorPlugin,
  useEditorSelector,
  useElement,
  useFocusedLast,
  useRemoveNodeButton,
  useSelected,
} from 'platejs/react'
import { Popover as PopoverPrimitive } from '@base-ui/react/popover'
import { useRender } from '@base-ui/react/use-render'

import { ExpandedSelectionToolbarContent } from '@/components/ui/floating-toolbar/expanded-selection-toolbar-content'
import type { SingleCellHandlers } from '../cell/single-cell-handlers'
import { SingleCellToolbarContent } from '../cell/single-cell-toolbar-content'
import { TableToolbarAnchor } from './table-toolbar-anchor'

const READY_DELAY_MS = 150

function ExpandedSelectionTableFloatingToolbarContent() {
  const { tf } = useEditorPlugin(TablePlugin)
  const { canMerge, canSplit } = useTableMergeState()

  if (!canMerge && !canSplit) return null

  return (
    <ExpandedSelectionToolbarContent
      canMerge={canMerge}
      canSplit={canSplit}
      onMerge={() => tf.table.merge()}
      onSplit={() => tf.table.split()}
    />
  )
}

function SingleCellTableFloatingToolbarContent() {
  const { tf } = useEditorPlugin(TablePlugin)
  const element = useElement<TTableElement>()
  const { props: deleteTableButtonProps } = useRemoveNodeButton({ element })
  const { canSplit } = useTableMergeState()
  const handlers: SingleCellHandlers = {
    deleteTableButtonProps,
    onDeleteColumn: () => tf.remove.tableColumn(),
    onDeleteRow: () => tf.remove.tableRow(),
    onInsertColumnAfter: () => tf.insert.tableColumn(),
    onInsertColumnBefore: () => tf.insert.tableColumn({ before: true }),
    onInsertRowAfter: () => tf.insert.tableRow(),
    onInsertRowBefore: () => tf.insert.tableRow({ before: true }),
    onSplit: () => tf.table.split(),
  }

  return <SingleCellToolbarContent canSplit={canSplit} handlers={handlers} />
}

function scheduleReady(setIsReady: React.Dispatch<boolean>) {
  const timeoutId = window.setTimeout(() => setIsReady(true), READY_DELAY_MS)

  return () => {
    window.clearTimeout(timeoutId)
    setIsReady(false)
  }
}

function useExpandedSelectionReady({ isPending }: { isPending: boolean }) {
  const [isReady, setIsReady] = React.useState(false)

  React.useEffect(() => {
    if (!isPending) return

    return scheduleReady(setIsReady)
  }, [isPending])

  return isReady && isPending
}

export function TableFloatingToolbar({ children }: { children: React.ReactElement }) {
  const selectedCellCount = useEditorSelector(
    (editor) => editor.getApi(TablePlugin).table.getSelectedCellIds()?.length ?? 0,
    [],
  )
  const selected = useSelected()
  const isFocusedLast = useFocusedLast()
  const isSingleCellToolbarOpen = isFocusedLast && selected && selectedCellCount === 0
  const isExpandedSelectionPending = isFocusedLast && selectedCellCount > 1
  const shouldRenderExpandedSelectionToolbar = useExpandedSelectionReady({
    isPending: isExpandedSelectionPending,
  })
  const isToolbarOpen = isSingleCellToolbarOpen || shouldRenderExpandedSelectionToolbar
  const [anchor, setAnchor] = React.useState<Element | null>(null)
  const anchoredTable = useRender({ render: children, ref: setAnchor })

  return (
    <TableToolbarAnchor.Provider value={anchor}>
      {anchoredTable}
      <PopoverPrimitive.Root open={isToolbarOpen} modal={false}>
        {isSingleCellToolbarOpen && <SingleCellTableFloatingToolbarContent />}
        {shouldRenderExpandedSelectionToolbar && <ExpandedSelectionTableFloatingToolbarContent />}
      </PopoverPrimitive.Root>
    </TableToolbarAnchor.Provider>
  )
}
