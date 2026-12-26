'use client'

import type { TableToolbarAction } from './table-toolbar-action'
import { ToolbarButton } from '@/components/ui/toolbar/toolbar-button'

export function TableToolbarActionButton({ icon, onClick, tooltip }: TableToolbarAction) {
  return (
    <ToolbarButton onClick={onClick} onMouseDown={(e) => e.preventDefault()} tooltip={tooltip}>
      {icon}
    </ToolbarButton>
  )
}
