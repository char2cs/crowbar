'use client'

import {
  TableCellHeaderPlugin,
  TableCellPlugin,
  TablePlugin,
  TableRowPlugin,
} from '@platejs/table/react'

import { TableCellElement } from '@/components/ui/table-cell-element'
import { TableCellHeaderElement } from '@/components/ui/table-cell-header-element'
import { TableElement } from '@/components/ui/table-element'
import { TableRowElement } from '@/components/ui/table-row-element'

export const TableKit = [
  TablePlugin.withComponent(TableElement),
  TableRowPlugin.withComponent(TableRowElement),
  TableCellPlugin.withComponent(TableCellElement),
  TableCellHeaderPlugin.withComponent(TableCellHeaderElement),
]
