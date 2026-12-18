'use client'

import {
  ArrowDownIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  ArrowUpIcon,
  TrashIcon,
  XIcon,
} from '@phosphor-icons/react'

import type { SingleCellHandlers } from './single-cell-handlers'
import { TableCellActions } from '../action/table-cell-actions'
import type { TableToolbarAction } from '../action/table-toolbar-action'
import { TableToolbarActionGroup } from '../action/table-toolbar-action-group'
import { TableToolbarShell } from '../toolbar/table-toolbar-shell'
import { ToolbarButton } from '@/components/ui/toolbar/toolbar-button'
import { ToolbarGroup } from '@/components/ui/toolbar/toolbar-group'

function rowActions(handlers: SingleCellHandlers): TableToolbarAction[] {
  return [
    { icon: <ArrowUpIcon />, tooltip: 'Insert row before', onClick: handlers.onInsertRowBefore },
    { icon: <ArrowDownIcon />, tooltip: 'Insert row after', onClick: handlers.onInsertRowAfter },
    { icon: <XIcon />, tooltip: 'Delete row', onClick: handlers.onDeleteRow },
  ]
}

function columnActions(handlers: SingleCellHandlers): TableToolbarAction[] {
  return [
    {
      icon: <ArrowLeftIcon />,
      tooltip: 'Insert column before',
      onClick: handlers.onInsertColumnBefore,
    },
    {
      icon: <ArrowRightIcon />,
      tooltip: 'Insert column after',
      onClick: handlers.onInsertColumnAfter,
    },
    { icon: <XIcon />, tooltip: 'Delete column', onClick: handlers.onDeleteColumn },
  ]
}

type SingleCellToolbarContentProps = {
  canSplit: boolean
  handlers: SingleCellHandlers
}

export function SingleCellToolbarContent({ canSplit, handlers }: SingleCellToolbarContentProps) {
  return (
    <TableToolbarShell>
      <TableCellActions canMerge={false} canSplit={canSplit} onSplit={handlers.onSplit}>
        <ToolbarGroup>
          <ToolbarButton tooltip="Delete table" {...handlers.deleteTableButtonProps}>
            <TrashIcon />
          </ToolbarButton>
        </ToolbarGroup>
      </TableCellActions>
      <TableToolbarActionGroup actions={rowActions(handlers)} />
      <TableToolbarActionGroup actions={columnActions(handlers)} />
    </TableToolbarShell>
  )
}
