import type { MergeStrategy } from './merge-strategy'

export interface StrategyInput {
  folderId: string
  stored: MergeStrategy
  refresh(): void
  fail(error: unknown): void
}
