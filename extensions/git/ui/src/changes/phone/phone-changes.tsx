import type { ChangesFeed } from '@/changes/feed/changes-feed'
import { useChanges } from '@/changes/feed/use-changes'
import { GitError } from '@/changes/panel/git-error'
import { ReadProblem } from '@/changes/panel/read-problem'
import { CardChanges } from './card/card-changes'
import { BranchLine } from './list/branch-line'
import { PhonePage } from './phone-page'

const LOADING = 'Loading changes…'
const UNREAD = 'The changes could not be read.'
const AWAY = 'Your computer can’t be reached.'

function Waiting({ problem, onRetry }: { problem: string | null; onRetry(): void }) {
  return (
    <div className="ph">
      {problem !== null && <ReadProblem said={problem} onRetry={onRetry} />}
      {problem === null && <p className="ph-note">{LOADING}</p>}
    </div>
  )
}

function problemOf({ failed, away }: ChangesFeed): string | null {
  if (!failed) return null
  return away ? AWAY : UNREAD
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
  const feed = useChanges(folderId)
  const { status, refresh } = feed
  if (status === null) return <Waiting problem={problemOf(feed)} onRetry={refresh} />
  const { error, merge, branch } = status
  if (error !== null) return <Unreadable branch={branch} reason={error} onRetry={refresh} />
  if (merge === null) return <PhonePage folderId={folderId} status={status} ticks={null} />
  return <CardChanges folderId={folderId} status={status} box={merge} refresh={refresh} />
}
