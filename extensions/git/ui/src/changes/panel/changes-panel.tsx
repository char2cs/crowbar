import type { ChangesStatus } from '@/changes/feed/changes-status'
import { useChanges } from '@/changes/feed/use-changes'
import { usePanelContext } from '@/changes/feed/use-panel-context'
import { MergeCard } from '@/changes/merge/card/merge-card'
import { PhoneChanges } from '@/changes/phone/phone-changes'
import { useCoarsePointer } from '@/changes/use-coarse-pointer'
import { useListing } from '@/listing/feed/use-listing'
import { BranchPill } from './branch-pill'
import { ChangedFiles } from './changed-files'
import { GitError } from './git-error'

const NO_REPOSITORY = 'No repository open'
const UNREAD = 'The changes could not be read.'

function StatusPill({ status }: { status: ChangesStatus }) {
  return status.branch === '' ? null : <BranchPill branch={status.branch} parent={status.parent} />
}

function Unread() {
  return (
    <p className="ch-empty" role="alert">
      {UNREAD}
    </p>
  )
}

interface FolderChangesProps {
  folderId: string
  compact: boolean
}

function FolderChanges({ folderId, compact }: FolderChangesProps) {
  const { status, failed, refresh } = useChanges(folderId)
  const listing = useListing({ wsId: folderId })
  if (status === null) return failed ? <Unread /> : null
  if (status.error !== null) {
    return (
      <>
        <StatusPill status={status} />
        <GitError reason={status.error} />
      </>
    )
  }
  return (
    <>
      <StatusPill status={status} />
      {status.merge && <MergeCard folderId={folderId} box={status.merge} refresh={refresh} />}
      <ChangedFiles
        folderId={folderId}
        listing={listing}
        threads={status.threads}
        compact={compact}
      />
    </>
  )
}

function NoRepository({ coarse }: { coarse: boolean }) {
  if (!coarse) return <p className="ch-empty">{NO_REPOSITORY}</p>
  return (
    <div className="ph">
      <p className="ph-note">{NO_REPOSITORY}</p>
    </div>
  )
}

export function ChangesPanel({ compact }: { compact: boolean }) {
  const { folderId } = usePanelContext()
  const coarse = useCoarsePointer()
  if (folderId === undefined) return <NoRepository coarse={coarse} />
  if (coarse) return <PhoneChanges key={folderId} folderId={folderId} />
  return <FolderChanges key={folderId} folderId={folderId} compact={compact} />
}
