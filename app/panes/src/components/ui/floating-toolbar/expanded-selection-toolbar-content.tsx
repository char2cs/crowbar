'use client'

import type { ComponentProps } from 'react'

import { TableCellActions } from '../table/action/table-cell-actions'
import { TableToolbarShell } from '../table/toolbar/table-toolbar-shell'

export function ExpandedSelectionToolbarContent(props: ComponentProps<typeof TableCellActions>) {
  return (
    <TableToolbarShell>
      <TableCellActions {...props} />
    </TableToolbarShell>
  )
}
