import type { ViewedChange } from '@/frame/viewed-change'
import { useCallback } from 'react'
import { getViewed, setViewed } from '../api/review-viewed-api'
import { applyViewedChange, clearChange, markChange } from '../lib/review-viewed'
import type { GitDiff } from '../types/git-diff'
import type { ReviewViewed } from '../types/review-viewed'
import type { ViewedMap } from '../types/viewed-map'
import { useReviewFeed } from './use-review-feed'

const NOTHING_VIEWED: ViewedMap = {}

export function useReviewViewed(wsId: string): ReviewViewed {
  const { value: viewed, loaded, failed, replace } = useReviewFeed(wsId, getViewed, NOTHING_VIEWED)

  const apply = useCallback(
    (change: ViewedChange) => {
      replace(applyViewedChange(viewed, change))
      setViewed(wsId, change).then(replace, () => replace(viewed))
    },
    [wsId, viewed, replace],
  )

  const markViewed = useCallback((files: readonly GitDiff[]) => apply(markChange(files)), [apply])
  const unmarkViewed = useCallback(
    (files: readonly GitDiff[]) => apply(clearChange(files)),
    [apply],
  )

  return { viewed, loaded, failed, markViewed, unmarkViewed }
}
