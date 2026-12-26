'use client'

import type * as React from 'react'

import { BlockSelectionPlugin } from '@platejs/selection/react'
import { useTableValue } from '@platejs/table/react'
import { DotsSixVerticalIcon } from '@phosphor-icons/react'
import { type TTableRowElement, KEYS } from 'platejs'
import {
  type PlateElementProps,
  PlateElement,
  useEditorRef,
  useElementSelector,
  usePluginOption,
  useReadOnly,
} from 'platejs/react'

import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'

const HANDLE_CLASS = cn(
  '-translate-y-1/2 absolute top-1/2 left-0 z-51 h-6 w-4 p-0 focus-visible:ring-0 focus-visible:ring-offset-0',
  'opacity-0 transition-opacity duration-100 group-hover/row:opacity-100 group-data-[table-resizing=true]/row:opacity-0',
)

function RowSelectHandle({ onSelect }: { onSelect: VoidFunction }) {
  return (
    <Button variant="outline" aria-label="Select row" className={HANDLE_CLASS} onClick={onSelect}>
      <DotsSixVerticalIcon className="text-muted-foreground" />
    </Button>
  )
}

function useRowMinHeight() {
  const rowIndex = useElementSelector(([, path]) => path.at(-1) as number, [], { key: KEYS.tr })
  const rowSize = useElementSelector(([node]) => (node as TTableRowElement).size, [], {
    key: KEYS.tr,
  })
  const rowSizeOverrides = useTableValue('rowSizeOverrides')

  return rowSizeOverrides.get?.(rowIndex) ?? rowSize
}

export function TableRowElement({ children, ...props }: PlateElementProps<TTableRowElement>) {
  const { element } = props
  const readOnly = useReadOnly()
  const editor = useEditorRef()
  const rowMinHeight = useRowMinHeight()
  const isSelectionAreaVisible = usePluginOption(BlockSelectionPlugin, 'isSelectionAreaVisible')
  const hasControls = !readOnly && !isSelectionAreaVisible
  const style = {
    ...props.style,
    '--tableRowMinHeight': rowMinHeight ? `${rowMinHeight}px` : undefined,
  } as React.CSSProperties

  return (
    <PlateElement {...props} as="tr" className="group/row" style={style}>
      {hasControls && (
        <td className="w-2 min-w-2 max-w-2 select-none p-0" contentEditable={false}>
          <RowSelectHandle onSelect={() => editor.tf.select(element)} />
        </td>
      )}

      {children}
    </PlateElement>
  )
}
