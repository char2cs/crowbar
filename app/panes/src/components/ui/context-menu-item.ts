import type * as React from 'react'

export interface ContextMenuItem {
  id: string
  label: string
  icon?: React.ReactNode
  onClick: VoidFunction
  separator?: boolean
  disabled?: boolean
  shortcut?: string
  keybinding?: React.ReactNode
  className?: string
  items?: ContextMenuItem[]
  closeOnClick?: boolean
}
