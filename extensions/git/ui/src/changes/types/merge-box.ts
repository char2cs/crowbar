import type { MergeStrategy } from './merge-strategy'
import type { MergeWork } from './merge-work'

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
