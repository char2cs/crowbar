import type { DropMode } from '@/components/tree-dnd/drop-mode'

export interface RowDropTarget {
  id: string
  mode: DropMode
  inRecents: boolean
}
