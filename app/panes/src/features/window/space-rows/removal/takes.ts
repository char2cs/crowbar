import type { RowFacts } from '@/features/window/space-rows/row-facts'

export interface Takes {
  (child: RowFacts, parentId: string): boolean
}
