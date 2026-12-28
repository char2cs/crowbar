import type { FollowedListing } from '@/listing/feed/followed-listing'
import { ChangedTree } from '@/changes/tree/changed-tree'
import { useViewedMarks } from '@/viewed/feed/use-viewed-marks'
import { ReadProblem } from './read-problem'

const FILES_UNREAD = 'Not all of the changed files could be loaded.'
const MARKS_UNREAD = 'The files marked as viewed could not be loaded.'

function countLine({ files, complete }: FollowedListing): string {
  const count = `${files.length}${complete ? '' : '+'}`
  return `Changed — ${count} file${count === '1' ? '' : 's'}`
}

interface ChangedFilesProps {
  folderId: string
  listing: FollowedListing
  threads: Readonly<Record<string, number>>
  compact: boolean
}

export function ChangedFiles({ folderId, listing, threads, compact }: ChangedFilesProps) {
  const { marks, failed, change, refresh } = useViewedMarks(folderId)
  return (
    <>
      {listing.loaded && <p className="ch-count">{countLine(listing)}</p>}
      {listing.failed && <ReadProblem said={FILES_UNREAD} onRetry={listing.refresh} />}
      {failed && <ReadProblem said={MARKS_UNREAD} onRetry={refresh} />}
      <ChangedTree
        files={listing.files}
        threads={threads}
        marks={marks}
        compact={compact}
        onView={change}
      />
    </>
  )
}
