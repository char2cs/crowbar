import { useChanges } from '../hooks/use-changes'
import { usePanelContext } from '../hooks/use-panel-context'
import { useViewedToggle } from '../hooks/use-viewed-toggle'
import type { ChangesFeed } from '../types/changes-feed'
import type { ChangesStatus } from '../types/changes-status'
import { BranchPill } from './branch-pill'
import { ChangedTree } from './changed-tree'
import { GitError } from './git-error'
import { MergeCard } from './merge-card'

const NO_REPOSITORY = 'No repository open'
const UNREAD = 'The changes could not be read.'

function countLine(count: number): string {
  return `Changed — ${count} file${count === 1 ? '' : 's'}`
}

interface LoadedProps {
  folderId: string
  status: ChangesStatus
  feed: ChangesFeed
  compact: boolean
}

function LoadedChanges({ folderId, status, feed, compact }: LoadedProps) {
  const toggle = useViewedToggle(folderId, feed)
  const pill =
    status.branch === '' ? null : <BranchPill branch={status.branch} parent={status.parent} />
  if (status.error !== null) {
    return (
      <>
        {pill}
        <GitError reason={status.error} />
      </>
    )
  }
  return (
    <>
      {pill}
      {status.merge && (
        <MergeCard key={folderId} folderId={folderId} box={status.merge} refresh={feed.refresh} />
      )}
      <p className="ch-count">{countLine(status.files.length)}</p>
      <ChangedTree status={status} viewed={feed.viewed} toggle={toggle} compact={compact} />
    </>
  )
}

export function ChangesPanel({ compact }: { compact: boolean }) {
  const { folderId } = usePanelContext()
  const feed = useChanges(folderId ?? null)
  if (folderId === undefined) return <p className="ch-empty">{NO_REPOSITORY}</p>
  if (feed.status === null) return feed.failed ? <GitError reason={UNREAD} /> : null
  return <LoadedChanges folderId={folderId} status={feed.status} feed={feed} compact={compact} />
}
