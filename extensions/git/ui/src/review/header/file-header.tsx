import type { FileDiffMetadata, Hunk } from '@pierre/diffs'
import type { ListedFile } from '@/listing/listed-file'
import { statusLetter, statusTone } from '@/listing/status/status-appearance'
import type { ReviewPiece } from '@/review/piece/review-piece'
import type { ReviewThread } from '@/review/thread/review-thread'
import { PatchStateNotice } from '@/review/window/patch-state-notice'
import type { PatchState } from '@/review/window/plan/patch-state'
import type { FileHeaderActions } from './file-header-actions'
import { FileModeNote } from './file-mode-note'
import { FileName } from './file-name'
import { FileThreadCount } from './file-thread-count'
import { ViewedToggle } from './viewed-toggle'

interface FileHeaderProps {
  piece: ReviewPiece
  diff: FileDiffMetadata
  threads: readonly ReviewThread[]
  state: PatchState | undefined
  actions: FileHeaderActions
}

function PartNote({ part, number, count }: ReviewPiece) {
  if (!part) return null
  return (
    <span className="rv-muted rv-clips">
      Part {number} of {count}, from line {part.newStart || part.oldStart}
    </span>
  )
}

function LineCounts({ file, hunks }: { file: ListedFile; hunks: readonly Hunk[] }) {
  const isCounted = file.additions + file.deletions > 0
  const additions = hunks.reduce((sum, hunk) => sum + hunk.additionLines, 0)
  const deletions = hunks.reduce((sum, hunk) => sum + hunk.deletionLines, 0)
  const shown = isCounted ? file : { additions, deletions }
  return (
    <span className="rv-mono rv-file-counts">
      {shown.additions > 0 && <span className="rv-added">+{shown.additions}</span>}
      {shown.deletions > 0 && <span className="rv-deleted">-{shown.deletions}</span>}
    </span>
  )
}

export function FileHeader({ piece, diff, threads, state, actions }: FileHeaderProps) {
  const { id, file, viewed } = piece
  const { path, oldPath, oldMode, newMode } = file
  const revealFirst = () => {
    const [{ lineNumber: number, side }] = threads
    actions.reveal({ path, line: { number, side } })
  }
  return (
    <div className="rv-file-header">
      <span className="rv-file-letter" data-tone={statusTone(file.status)} title={file.status}>
        {statusLetter(file.status)}
      </span>
      <FileName path={path} oldPath={oldPath} />
      <div className="rv-file-facts">
        <PartNote {...piece} />
        <LineCounts file={file} hunks={diff.hunks} />
        <FileModeNote prevMode={oldMode} mode={newMode} />
        <ViewedToggle viewed={viewed} onToggle={() => actions.toggleViewed(piece)} />
        <FileThreadCount count={threads.length} onReveal={revealFirst} />
        <PatchStateNotice state={state} onRetry={() => actions.retry(id)} />
      </div>
    </div>
  )
}
