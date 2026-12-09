import { MERGE_STRATEGIES } from '../lib/merge-strategies'
import type { MergeStrategy } from '../types/merge-strategy'

interface StrategySelectProps {
  value: MergeStrategy
  onChoose(strategy: MergeStrategy): void
}

function isStrategy(value: string): value is MergeStrategy {
  return MERGE_STRATEGIES.some((copy) => copy.value === value)
}

export function StrategySelect({ value, onChoose }: StrategySelectProps) {
  return (
    <select
      className="ch-select"
      aria-label="Merge strategy"
      value={value}
      onChange={(event) => isStrategy(event.target.value) && onChoose(event.target.value)}
    >
      {MERGE_STRATEGIES.map((copy) => (
        <option key={copy.value} value={copy.value}>
          {copy.label}
        </option>
      ))}
    </select>
  )
}
