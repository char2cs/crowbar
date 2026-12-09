import { useCallback } from 'react'
import { getViewed, setViewed } from '../api/review-viewed-api'
import { applyViewedChange, viewedChangeOf } from '../lib/review-viewed'
import type { GitDiff } from '../types/git-types'
import { useReviewFeed } from './use-review-feed'

export interface ReviewViewed {
  viewed: Readonly<Record<string, string>>
  loaded: boolean
  setFilesViewed: (files: readonly GitDiff[], value: boolean) => void
}

const NOTHING_VIEWED: Record<string, string> = {}

export function useReviewViewed(wsId: string): ReviewViewed {
  const { value: viewed, loaded, replace } = useReviewFeed(wsId, getViewed, NOTHING_VIEWED)

  const setFilesViewed = useCallback(
    (files: readonly GitDiff[], value: boolean) => {
      const change = viewedChangeOf(files, value)
      replace(applyViewedChange(viewed, change))
      setViewed(wsId, change).then(replace, () => replace(viewed))
    },
    [wsId, viewed, replace],
  )

  return { viewed, loaded, setFilesViewed }
}
