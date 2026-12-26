'use client'

import type { TableToolbarAction } from './table-toolbar-action'
import { TableToolbarActionButton } from './table-toolbar-action-button'
import { ToolbarGroup } from '@/components/ui/toolbar/toolbar-group'

export function TableToolbarActionGroup({ actions }: { actions: TableToolbarAction[] }) {
  return (
    <ToolbarGroup>
      {actions.map((action) => (
        <TableToolbarActionButton key={action.tooltip} {...action} />
      ))}
    </ToolbarGroup>
  )
}
