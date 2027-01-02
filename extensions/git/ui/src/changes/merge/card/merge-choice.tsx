import { canMerge, confirmLabel } from '@/changes/merge/note/merge-facts'
import { StrategySelect } from '@/changes/merge/strategy/strategy-select'
import type { MergeCardState } from './merge-card-state'

export function MergeChoice({ card }: { card: MergeCardState }) {
  const { box } = card
  return (
    <>
      <StrategySelect value={box.strategy} onChoose={card.chooseStrategy} />
      <button
        type="button"
        className="ch-button ch-button-primary"
        disabled={!canMerge(box)}
        onClick={card.merge}
      >
        {confirmLabel(box)}
      </button>
    </>
  )
}
