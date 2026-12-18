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

export function CommitForm({ card }: { card: MergeCardState }) {
  const { box, paths } = card
  const drafted = card.message.trim() !== ''
  return (
    <div className="ch-commit">
      <ul className="ch-paths">
        {box.uncommitted.map((path) => (
          <li key={path}>
            <label className="ch-path">
              <input
                type="checkbox"
                checked={!card.skipped.has(path)}
                onChange={() => card.togglePath(path)}
              />
              <span className="ch-path-name">{path}</span>
            </label>
          </li>
        ))}
      </ul>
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
        disabled={!drafted || !canCommit(box, paths.length)}
        onClick={card.commit}
      >
        {commitLabel(box, paths.length)}
      </button>
    </div>
  )
}
