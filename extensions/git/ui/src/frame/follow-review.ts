import { events } from '@crowbar/pane-sdk'
import type { ReviewChanged } from './review-changed'

const REVIEW_CHANGED_EVENT = 'git.review-changed'

function isAboutMarks(changed: ReviewChanged | null): changed is ReviewChanged {
  return Boolean(changed?.marked || changed?.cleared)
}

export function followMarks(changed: (change: ReviewChanged) => void): () => void {
  return events.on(REVIEW_CHANGED_EVENT, (payload) => {
    const change = payload as ReviewChanged | null
    if (isAboutMarks(change)) changed(change)
  })
}

export function followThreads(changed: () => void): () => void {
  return events.on(REVIEW_CHANGED_EVENT, (payload) => {
    if (!isAboutMarks(payload as ReviewChanged | null)) changed()
  })
}
