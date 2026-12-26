import type { SplitDirection } from '../split-direction'

export type LayoutNode =
  | { type: 'pane'; id: string }
  | {
      type: 'split'
      id: string
      direction: SplitDirection
      sizes: [number, number]
      first: LayoutNode
      second: LayoutNode
    }
