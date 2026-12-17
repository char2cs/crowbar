import type { MenuItem } from '@/components/ui/menu-item'

export interface DropdownSection {
  id: string
  label?: string
  items: MenuItem[]
}
