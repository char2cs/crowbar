import { useState } from 'react'
import { setMergeStrategy } from '../api/changes-api'
import type { MergeStrategy } from '../types/merge-strategy'
import type { StrategyChoice } from '../types/strategy-choice'
import type { StrategyInput } from '../types/strategy-input'

interface Pending {
  from: MergeStrategy
  to: MergeStrategy
}

export function useStrategyChoice(input: StrategyInput): StrategyChoice {
  const { folderId, stored, refresh, fail } = input
  const [pending, setPending] = useState<Pending | null>(null)
  const strategy = pending?.from === stored ? pending.to : stored

  const rollBack = (error: unknown) => {
    setPending(null)
    fail(error)
  }

  const choose = (next: MergeStrategy) => {
    setPending({ from: stored, to: next })
    setMergeStrategy(folderId, next).then(refresh, rollBack)
  }

  return { strategy, choose }
}
