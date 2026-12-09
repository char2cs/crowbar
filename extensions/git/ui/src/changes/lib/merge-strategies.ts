import type { MergeStrategy } from '../types/merge-strategy'

interface StrategyCopy {
  value: MergeStrategy
  label: string
  confirm: string
}

export const MERGE_STRATEGIES: readonly StrategyCopy[] = [
  { value: 'merge', label: 'Create a merge commit', confirm: 'Create merge commit' },
  { value: 'squash', label: 'Squash and merge', confirm: 'Squash & merge' },
  { value: 'rebase', label: 'Rebase and merge', confirm: 'Rebase & merge' },
]

export function confirmCopy(strategy: MergeStrategy): string {
  return MERGE_STRATEGIES.find((copy) => copy.value === strategy)?.confirm ?? ''
}
