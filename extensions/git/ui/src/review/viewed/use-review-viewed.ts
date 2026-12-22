import type { ViewedChange } from '@/frame/viewed-change'
import { useCallback } from 'react'
import { getViewed, setViewed } from '@/review/gitcall/review-viewed-api'
import { applyViewedChange, clearChange, markChange } from './review-viewed'
import type { GitDiff } from '@/review/file/git-diff'
import type { ReviewViewed } from '@/review/viewed/model/review-viewed'
import type { ViewedMap } from '@/review/viewed/model/viewed-map'
import { useReviewFeed } from '@/review/thread/feed/use-review-feed'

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
