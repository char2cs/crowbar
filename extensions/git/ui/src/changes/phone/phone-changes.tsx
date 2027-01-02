import { useChanges } from '@/changes/feed/use-changes'
import { GitError } from '@/changes/panel/git-error'
import { ReadProblem } from '@/changes/panel/read-problem'
import { CardChanges } from './card/card-changes'
import { BranchLine } from './list/branch-line'
import { PhonePage } from './phone-page'

const LOADING = 'Loading changes…'
const UNREAD = 'The changes could not be read.'

function Waiting({ failed, onRetry }: { failed: boolean; onRetry(): void }) {
  return (
    <div className="ph">
      {failed && <ReadProblem said={UNREAD} onRetry={onRetry} />}
      {!failed && <p className="ph-note">{LOADING}</p>}
    </div>
  )
}

interface UnreadableProps {
  branch: string
  reason: string
  onRetry(): void
}

function Unreadable({ branch, reason, onRetry }: UnreadableProps) {
  return (
    <div className="ph">
      <BranchLine branch={branch} />
      <GitError reason={reason} />
      <button type="button" className="ph-retry" onClick={onRetry}>
        Try again
      </button>
    </div>
  )
}

export function PhoneChanges({ folderId }: { folderId: string }) {
  const { status, failed, refresh } = useChanges(folderId)
  if (status === null) return <Waiting failed={failed} onRetry={refresh} />
  const { error, merge, branch } = status
  if (error !== null) return <Unreadable branch={branch} reason={error} onRetry={refresh} />
  if (merge === null) return <PhonePage folderId={folderId} status={status} ticks={null} />
  return <CardChanges folderId={folderId} status={status} box={merge} refresh={refresh} />
}
