import type { SplitDirection } from './split-direction'
import type { SplitPlacement } from './split-placement'

export type InsertAt =
  | { kind: 'split'; targetPaneId: string; direction: SplitDirection; placement: SplitPlacement }
  | { kind: 'view'; projectId: string; after?: string | null }
