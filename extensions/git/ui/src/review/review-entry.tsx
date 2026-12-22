import { followTheme } from '@crowbar/pane-sdk'
import { useEffect } from 'react'
import type { DiffScope } from '@/review/file/diff-scope'
import type { GitCommit } from '@/review/gitcall/git-commit'
import { getGitLog } from '@/review/gitcall/git-commits-api'
import { BranchReviewPane } from '@/review/pane/branch-review-pane'
import { useScopedRead } from '@/review/read/use-scoped-read'
import '@/review/review.css'
import type { ReviewClient } from './review-client'
import { useReviewSession } from './session/use-review-session'

const NO_COMMITS: GitCommit[] = []

function readLog(scope: DiffScope): Promise<GitCommit[]> {
  return getGitLog(scope.wsId)
}

export function ReviewEntry({ client }: { client: ReviewClient }) {
  useEffect(() => followTheme(client), [client])
  const { session, setView, setDiffStyle } = useReviewSession(client)
  useScopedRead(session.wsId, undefined, readLog, NO_COMMITS)
  if (!session.wsId) return null
  return (
    <div className="rv-root">
      <BranchReviewPane
        wsId={session.wsId}
        view={session.view}
        onViewChange={setView}
        diffStyle={session.diffStyle}
        onDiffStyleChange={setDiffStyle}
        reveal={session.reveal}
        isActivePane={session.active}
      />
    </div>
  )
}
