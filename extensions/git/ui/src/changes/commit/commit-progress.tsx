import { ReadProblem } from '@/changes/panel/read-problem'
import type { FollowedListing } from '@/listing/feed/followed-listing'

const UNREAD = 'Not all of the uncommitted files could be loaded.'
const READING = 'Loading the rest of the uncommitted files…'

export function CommitProgress({ uncommitted }: { uncommitted: FollowedListing }) {
  const { loaded, complete, failed, refresh } = uncommitted
  const reading = loaded && !complete
  return (
    <>
      {reading && !failed && <p className="ch-note ch-note-muted">{READING}</p>}
      {failed && <ReadProblem said={UNREAD} onRetry={refresh} />}
    </>
  )
}
