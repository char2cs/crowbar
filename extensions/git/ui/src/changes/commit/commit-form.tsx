import { CheckBox } from '@/review/control/check-box'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'
import type { ListedFile } from '@/listing/listed-file'
import { VirtualRows } from '@/rows/virtual-rows'
import { CommitFields } from './commit-fields'
import { CommitProgress } from './commit-progress'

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
  const { files } = card.uncommitted
  return (
    <>
      <div className="ch-paths">
        <VirtualRows count={files.length}>
          {(index) => <PathRow key={files[index].path} card={card} file={files[index]} />}
        </VirtualRows>
      </div>
      <CommitProgress uncommitted={card.uncommitted} />
    </>
  )
}

export function CommitForm({ card }: { card: MergeCardState }) {
  return (
    <div className="ch-commit">
      <PathList card={card} />
      <CommitFields card={card} />
    </div>
  )
}
