import type { ReactNode } from 'react'

export interface MenuItem {
  id: string
  label: string
  icon?: ReactNode
  onClick: VoidFunction
  disabled?: boolean
  separator?: boolean
  keybinding?: ReactNode
  className?: string
}
