import { GitMerge } from '@phosphor-icons/react'
import { ICON_HEADER } from '@/changes/tree/status/icon-size'
import { useMergeCard } from './use-merge-card'
import {
  canMerge,
  confirmLabel,
  mergeTitle,
  offersCommit,
  showsMergeContent,
} from '@/changes/merge/note/merge-facts'
import type { MergeCardInput } from './merge-card-input'
import { CommitForm } from '@/changes/commit/commit-form'
import { MergeNotesList } from './merge-notes-list'
import { StrategySelect } from '@/changes/merge/strategy/strategy-select'

export function MergeCard(input: MergeCardInput) {
  const card = useMergeCard(input)
  const { box } = card
  return (
    <section className="ch-card" aria-label="Merge">
      <header className="ch-card-head">
        <GitMerge size={ICON_HEADER} className="ch-glyph" aria-hidden />
        <span>{mergeTitle(box)}</span>
      </header>
      {showsMergeContent(box) && (
        <div className="ch-card-body">
          {offersCommit(box) && <CommitForm card={card} />}
          <StrategySelect value={box.strategy} onChoose={card.chooseStrategy} />
          <button
            type="button"
            className="ch-button ch-button-primary"
            disabled={!canMerge(box)}
            onClick={card.merge}
          >
            {confirmLabel(box)}
          </button>
          <MergeNotesList notes={card.notes} />
        </div>
      )}
    </section>
  )
}
