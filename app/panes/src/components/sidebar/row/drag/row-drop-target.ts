import type { DropMode } from '@/components/tree-dnd/policy/drop-mode'

export interface RowDropTarget {
  id: string
  mode: DropMode
  inRecents: boolean
}
