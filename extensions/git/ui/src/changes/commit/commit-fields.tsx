import type { KeyboardEvent } from 'react'
import { canCommit, commitLabel } from '@/changes/merge/note/merge-facts'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'

const PLACEHOLDER = 'Describe the change…'
const SUBMIT_KEY = 'Enter'

function submitOnEnter(event: KeyboardEvent<HTMLTextAreaElement>, commit: () => void): void {
  if (event.key !== SUBMIT_KEY || event.shiftKey) return
  event.preventDefault()
  commit()
}

export function CommitFields({ card }: { card: MergeCardState }) {
  const { box, ticked } = card
  const drafted = card.message.trim() !== ''
  return (
    <>
      <textarea
        className="ch-message"
        rows={2}
        placeholder={PLACEHOLDER}
        value={card.message}
        onChange={(event) => card.setMessage(event.target.value)}
        onKeyDown={(event) => submitOnEnter(event, card.commit)}
      />
      <button
        type="button"
        className="ch-button"
        disabled={!drafted || !canCommit(box, ticked)}
        onClick={card.commit}
      >
        {commitLabel(box, ticked)}
      </button>
    </>
  )
}
