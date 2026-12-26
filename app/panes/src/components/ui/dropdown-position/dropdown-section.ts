import type { MenuItem } from '@/components/ui/context-menu/menu-item'

export interface DropdownSection {
  id: string
  label?: string
  items: MenuItem[]
}
