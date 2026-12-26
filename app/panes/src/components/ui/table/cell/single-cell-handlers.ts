import type { ComponentProps } from 'react'

import type { ToolbarButton } from '@/components/ui/toolbar/toolbar-button'

export type SingleCellHandlers = {
  deleteTableButtonProps: ComponentProps<typeof ToolbarButton>
  onDeleteColumn: VoidFunction
  onDeleteRow: VoidFunction
  onInsertColumnAfter: VoidFunction
  onInsertColumnBefore: VoidFunction
  onInsertRowAfter: VoidFunction
  onInsertRowBefore: VoidFunction
  onSplit: VoidFunction
}
