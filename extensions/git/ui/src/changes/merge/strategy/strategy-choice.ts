import type { MergeStrategy } from './merge-strategy'

export interface StrategyChoice {
  strategy: MergeStrategy
  choose(strategy: MergeStrategy): void
}
