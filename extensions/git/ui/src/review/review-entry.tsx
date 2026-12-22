import { followTheme } from '@crowbar/pane-sdk'
import { useEffect } from 'react'
import { BranchReviewPane } from '@/review/pane/branch-review-pane'
import '@/review/review.css'
import type { ReviewClient } from './review-client'
import { useReviewSession } from './session/use-review-session'

export function ReviewEntry({ client }: { client: ReviewClient }) {
  useEffect(() => followTheme(client), [client])
  const { session, setView, setDiffStyle } = useReviewSession(client)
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
