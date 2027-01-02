import { open } from '@crowbar/pane-sdk'
import type { ReactNode } from 'react'
import type { ChangesStatus } from '@/changes/feed/changes-status'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'
import { ReadProblem } from '@/changes/panel/read-problem'
import type { Listing } from '@/listing/feed/listing'
import { useListing } from '@/listing/feed/use-listing'
import { useViewedMarks } from '@/viewed/feed/use-viewed-marks'
import { BranchLine } from './list/branch-line'
import { PhoneFileList } from './list/phone-file-list'
import './phone.css'

const FILES_UNREAD = 'Not all of the changed files could be loaded.'
const MARKS_UNREAD = 'The files marked as viewed could not be loaded.'

interface PhonePageProps {
  folderId: string
  status: ChangesStatus
  ticks: MergeCardState | null
  children?: ReactNode
}

function listingWords({ files, loaded, complete, failed }: Listing): string | null {
  if (failed) return null
  if (!loaded) return 'Loading changes…'
  if (!complete) return 'Loading more files…'
  return files.length === 0 ? 'No changed files.' : null
}

export function PhonePage({ folderId, status, ticks, children }: PhonePageProps) {
  const listing = useListing({ wsId: folderId })
  const { marks, failed, refresh } = useViewedMarks(folderId)
  const words = listingWords(listing)
  return (
    <div className="ph">
      <BranchLine branch={status.branch} listing={listing} />
      {listing.failed && <ReadProblem said={FILES_UNREAD} onRetry={listing.refresh} />}
      {failed && <ReadProblem said={MARKS_UNREAD} onRetry={refresh} />}
      <PhoneFileList files={listing.files} threads={status.threads} marks={marks} ticks={ticks} />
      {words && <p className="ph-note">{words}</p>}
      <button type="button" className="ph-review" onClick={() => open('review', {})}>
        Review changes
      </button>
      {children}
    </div>
  )
}
