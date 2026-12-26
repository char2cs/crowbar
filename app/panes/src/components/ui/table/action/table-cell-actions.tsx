'use client'

import type * as React from 'react'

import {
  GridFourIcon,
  PaintBucketIcon,
  SquareSplitHorizontalIcon,
  UniteIcon,
} from '@phosphor-icons/react'

import {
  DropdownMenu,
  DropdownMenuPortal,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown/dropdown-menu'

import { TableBordersDropdownMenuContent } from './table-borders-dropdown-menu-content'
import { TableCellColorMenu } from '../cell/table-cell-color-menu'
import { TableToolbarActionButton } from './table-toolbar-action-button'
import { ToolbarButton } from '@/components/ui/toolbar/toolbar-button'
import { ToolbarGroup } from '@/components/ui/toolbar/toolbar-group'

type TableCellActionsProps = {
  canMerge: boolean
  canSplit: boolean
  onMerge?: VoidFunction
  onSplit?: VoidFunction
  children?: React.ReactNode
}

function BordersMenu() {
  return (
    <DropdownMenu modal={false}>
      <DropdownMenuTrigger render={<ToolbarButton tooltip="Cell borders" />}>
        <GridFourIcon />
      </DropdownMenuTrigger>

      <DropdownMenuPortal>
        <TableBordersDropdownMenuContent />
      </DropdownMenuPortal>
    </DropdownMenu>
  )
}

export function TableCellActions({
  canMerge,
  canSplit,
  children,
  onMerge,
  onSplit,
}: TableCellActionsProps) {
  return (
    <ToolbarGroup>
      <TableCellColorMenu tooltip="Background color">
        <PaintBucketIcon />
      </TableCellColorMenu>
      {canMerge && onMerge && (
        <TableToolbarActionButton icon={<UniteIcon />} tooltip="Merge cells" onClick={onMerge} />
      )}
      {canSplit && onSplit && (
        <TableToolbarActionButton
          icon={<SquareSplitHorizontalIcon />}
          tooltip="Split cell"
          onClick={onSplit}
        />
      )}
      <BordersMenu />
      {children}
    </ToolbarGroup>
  )
}
