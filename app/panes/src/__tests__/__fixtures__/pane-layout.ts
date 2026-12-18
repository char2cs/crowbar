import { nanoid } from 'nanoid'
import type { LayoutNode } from '@/features/panes/types/layout/layout-node'
import type { LayoutSplit } from '@/features/panes/types/layout/layout-split'
export function createSplit(
  direction: 'horizontal' | 'vertical',
  first: LayoutNode,
  second: LayoutNode,
  sizes: [number, number] = [50, 50],
): LayoutSplit {
  return { type: 'split', id: nanoid(), direction, sizes, first, second }
}
