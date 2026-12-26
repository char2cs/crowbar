import { CaretUpDown } from '@phosphor-icons/react'
import { ICON_HEADER } from '@/changes/tree/status/icon-size'
import { MERGE_STRATEGIES } from './merge-strategies'
import type { MergeStrategy } from './merge-strategy'

interface StrategySelectProps {
  value: MergeStrategy
  onChoose(strategy: MergeStrategy): void
}

function isStrategy(value: string): value is MergeStrategy {
  return MERGE_STRATEGIES.some((copy) => copy.value === value)
}

export function StrategySelect({ value, onChoose }: StrategySelectProps) {
  return (
    <span className="ch-select-frame">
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
      <CaretUpDown size={ICON_HEADER} aria-hidden />
    </span>
  )
}
