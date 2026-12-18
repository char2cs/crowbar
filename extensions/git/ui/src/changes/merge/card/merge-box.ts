import type { MergeStrategy } from '@/changes/merge/strategy/merge-strategy'
import type { MergeWork } from '@/changes/merge/run/merge-work'

export interface MergeBox {
  parent: string | null
  merged: boolean
  strategy: MergeStrategy
  blocked: string | null
  uncommitted: string[]
  work: MergeWork
  working: string | null
  error: string | null
}
