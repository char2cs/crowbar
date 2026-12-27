import type { KeyboardEvent } from 'react'
import { CheckBox } from '@/review/control/check-box'
import { canCommit, commitLabel } from '@/changes/merge/note/merge-facts'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'
import { ReadProblem } from '@/changes/panel/read-problem'
import type { ListedFile } from '@/listing/listed-file'
import { VirtualRows } from '@/rows/virtual-rows'

const PLACEHOLDER = 'Describe the change…'
const SUBMIT_KEY = 'Enter'
const UNREAD = 'Not all of the uncommitted files could be loaded.'
const READING = 'Loading the rest of the uncommitted files…'

function submitOnEnter(event: KeyboardEvent<HTMLTextAreaElement>, commit: () => void): void {
  if (event.key !== SUBMIT_KEY || event.shiftKey) return
  event.preventDefault()
  commit()
}

function PathRow({ card, file }: { card: MergeCardState; file: ListedFile }) {
  const { path } = file
  return (
    <label className="ch-path">
      <CheckBox checked={!card.skipped.has(path)} onChange={() => card.togglePath(path)} />
      <span className="ch-path-name">{path}</span>
    </label>
  )
}

function PathList({ card }: { card: MergeCardState }) {
  const { files, loaded, complete, failed, refresh } = card.uncommitted
  const reading = loaded && !complete
  return (
    <>
      <div className="ch-paths">
        <VirtualRows count={files.length}>
          {(index) => <PathRow key={files[index].path} card={card} file={files[index]} />}
        </VirtualRows>
      </div>
      {reading && !failed && <p className="ch-note ch-note-muted">{READING}</p>}
      {failed && <ReadProblem said={UNREAD} onRetry={refresh} />}
    </>
  )
}

export function CommitForm({ card }: { card: MergeCardState }) {
  const { box, ticked } = card
  const drafted = card.message.trim() !== ''
  return (
    <div className="ch-commit">
      <PathList card={card} />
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
    </div>
  )
}
