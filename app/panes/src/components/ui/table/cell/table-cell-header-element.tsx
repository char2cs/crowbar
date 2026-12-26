'use client'

import type * as React from 'react'

import { TableCellElement } from './table-cell-element'

export function TableCellHeaderElement(props: React.ComponentProps<typeof TableCellElement>) {
  return <TableCellElement {...props} isHeader />
}
