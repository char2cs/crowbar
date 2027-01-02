import { GitMerge } from '@phosphor-icons/react'
import { ICON_HEADER } from '@/changes/tree/icon-size'
import { useMergeCard } from './use-merge-card'
import {
  mergeTitle,
  offersCommit,
  offersMerge,
  showsMergeContent,
} from '@/changes/merge/note/merge-facts'
import type { MergeCardInput } from './merge-card-input'
import { CommitForm } from '@/changes/commit/commit-form'
import { MergeNotesList } from './merge-notes-list'
import { MergeChoice } from './merge-choice'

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
          {offersMerge(box) && <MergeChoice card={card} />}
          <MergeNotesList notes={card.notes} />
        </div>
      )}
    </section>
  )
}
