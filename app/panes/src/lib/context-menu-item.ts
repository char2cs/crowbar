import type { ReactNode } from 'react'

export interface ContextMenuItem {
  id: string
  label: string
  icon?: ReactNode
  onClick(): void
  separator?: boolean
  disabled?: boolean
  shortcut?: string
  keybinding?: ReactNode
  className?: string
  items?: ContextMenuItem[]
  closeOnClick?: boolean
}
