import { useState } from 'react'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'
import { MergeChoice } from '@/changes/merge/card/merge-choice'
import { MergeNotesList } from '@/changes/merge/card/merge-notes-list'
import { mergeTitle, offersMerge, showsMergeContent } from '@/changes/merge/note/merge-facts'
import { PhoneSection } from './phone-section'

export function MergeSection({ card }: { card: MergeCardState }) {
  const [open, setOpen] = useState(false)
  const { box, notes } = card
  if (!showsMergeContent(box)) return <p className="ph-merged">{mergeTitle(box)}</p>
  return (
    <PhoneSection title={mergeTitle(box)} open={open} onToggle={() => setOpen(!open)}>
      {offersMerge(box) && <MergeChoice card={card} />}
      <MergeNotesList notes={notes.filter((note) => note.tone === 'muted')} />
    </PhoneSection>
  )
}
