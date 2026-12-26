'use client'

import type { ComponentProps } from 'react'

import { TableCellActions } from '../action/table-cell-actions'
import { TableToolbarShell } from './table-toolbar-shell'

export function ExpandedSelectionToolbarContent(props: ComponentProps<typeof TableCellActions>) {
  return (
    <TableToolbarShell>
      <TableCellActions {...props} />
    </TableToolbarShell>
  )
}
