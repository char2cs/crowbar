import { useState } from 'react'
import { CommitFields } from '@/changes/commit/commit-fields'
import { CommitProgress } from '@/changes/commit/commit-progress'
import type { ChangesStatus } from '@/changes/feed/changes-status'
import type { MergeCardInput } from '@/changes/merge/card/merge-card-input'
import { MergeNotesList } from '@/changes/merge/card/merge-notes-list'
import { useMergeCard } from '@/changes/merge/card/use-merge-card'
import { offersCommit, showsMergeContent } from '@/changes/merge/note/merge-facts'
import { PhonePage } from '@/changes/phone/phone-page'
import { MergeSection } from './merge-section'
import { PhoneSection } from './phone-section'

interface CardChangesProps extends MergeCardInput {
  status: ChangesStatus
}

export function CardChanges({ status, ...input }: CardChangesProps) {
  const card = useMergeCard(input)
  const [committing, setCommitting] = useState(false)
  const offered = showsMergeContent(card.box) && offersCommit(card.box)
  const ticks = offered && committing ? card : null
  return (
    <PhonePage folderId={input.folderId} status={status} ticks={ticks}>
      {offered && (
        <PhoneSection title="Commit" open={committing} onToggle={() => setCommitting(!committing)}>
          <CommitProgress uncommitted={card.uncommitted} />
          <CommitFields card={card} />
        </PhoneSection>
      )}
      <MergeSection card={card} />
      <MergeNotesList notes={card.notes.filter((note) => note.tone === 'negative')} />
    </PhonePage>
  )
}
