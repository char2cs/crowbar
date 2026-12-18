import { useCallback, useMemo } from 'react'
import { clearViewed, markViewed } from '@/changes/api/changes-api'
import { withMarks, withoutMarks } from './apply-viewed'
import type { ChangesFeed } from '@/changes/feed/changes-feed'
import type { FolderMark } from '@/changes/tree/model/folder-mark'
import type { ViewedMarks } from './viewed-marks'
import type { ViewedToggle } from './viewed-toggle'

type Send = (folderId: string, marks: readonly FolderMark[]) => Promise<ViewedMarks>

export function useViewedToggle(
  folderId: string,
  feed: Pick<ChangesFeed, 'viewed' | 'replaceViewed'>,
): ViewedToggle {
  const { viewed, replaceViewed } = feed
  const apply = useCallback(
    (
      marks: readonly FolderMark[],
      next: (current: ViewedMarks, marks: readonly FolderMark[]) => ViewedMarks,
      send: Send,
    ) => {
      replaceViewed(next(viewed, marks))
      send(folderId, marks).then(replaceViewed, () => replaceViewed(viewed))
    },
    [folderId, viewed, replaceViewed],
  )
  return useMemo(
    () => ({
      mark: (marks) => apply(marks, withMarks, markViewed),
      unmark: (marks) => apply(marks, withoutMarks, clearViewed),
    }),
    [apply],
  )
}
