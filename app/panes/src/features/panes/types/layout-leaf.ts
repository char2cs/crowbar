import type { LayoutNode } from './layout-node'

export type LayoutLeaf = Extract<LayoutNode, { type: 'pane' }>
