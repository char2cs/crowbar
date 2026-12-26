'use client'

import type * as React from 'react'

import { TableToolbarPopoverContent } from './table-toolbar-popover-content'
import { Toolbar } from '@/components/ui/toolbar/toolbar'

const TOOLBAR_CLASS =
  'flex w-auto max-w-[80vw] flex-row overflow-x-auto rounded-md border bg-popover p-1 shadow-md print:hidden [&::-webkit-scrollbar]:hidden [scrollbar-width:none]'

export function TableToolbarShell({ children }: { children: React.ReactNode }) {
  return (
    <TableToolbarPopoverContent>
      <Toolbar className={TOOLBAR_CLASS} contentEditable={false}>
        {children}
      </Toolbar>
    </TableToolbarPopoverContent>
  )
}
