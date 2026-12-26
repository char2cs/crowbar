import type { LayoutNode } from './layout-node'

export type LayoutSplit = Extract<LayoutNode, { type: 'split' }>
