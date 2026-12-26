import { events } from '@crowbar/pane-sdk'
import { useCallback, useEffect, useState } from 'react'
import { getChanges, getViewed } from '@/changes/changes-api'
import { REVIEW_CHANGED_EVENT } from '@/frame/review-changed-event'
import { STATUS_CHANGED_EVENT } from '@/frame/status-changed-event'
import type { ChangesFeed } from './changes-feed'
import type { FeedState } from './feed-state'
import type { ViewedMarks } from '@/changes/viewed/viewed-marks'

const EMPTY: FeedState = { folderId: null, status: null, viewed: {}, failed: false }

function failedState(previous: FeedState, folderId: string): FeedState {
  if (previous.folderId === folderId) return { ...previous, failed: true }
  return { folderId, status: null, viewed: {}, failed: true }
}

function isStatusOf(payload: unknown, folderId: string): boolean {
  return payload instanceof Object && Reflect.get(payload, 'folderId') === folderId
}

function followStatus(folderId: string, refresh: () => void): () => void {
  return events.on(STATUS_CHANGED_EVENT, (payload) => isStatusOf(payload, folderId) && refresh())
}

function load(folderId: string, set: (update: (previous: FeedState) => FeedState) => void) {
  const watch = { cancelled: false }
  Promise.all([getChanges(folderId), getViewed(folderId)]).then(
    ([status, viewed]) => {
      if (!watch.cancelled) set(() => ({ folderId, status, viewed, failed: false }))
    },
    () => {
      if (!watch.cancelled) set((previous) => failedState(previous, folderId))
    },
  )
  return () => {
    watch.cancelled = true
  }
}

export function useChanges(folderId: string | null): ChangesFeed {
  const [state, setState] = useState<FeedState>(EMPTY)
  const [round, setRound] = useState(0)
  const refresh = useCallback(() => setRound((value) => value + 1), [])
  const replaceViewed = useCallback(
    (viewed: ViewedMarks) => setState((previous) => ({ ...previous, viewed })),
    [],
  )

  useEffect(() => (folderId === null ? undefined : load(folderId, setState)), [folderId, round])

  useEffect(() => events.on(REVIEW_CHANGED_EVENT, refresh), [refresh])

  useEffect(
    () => (folderId === null ? undefined : followStatus(folderId, refresh)),
    [folderId, refresh],
  )

  const shown = state.folderId === folderId ? state : EMPTY
  return {
    status: shown.status,
    viewed: shown.viewed,
    failed: shown.failed,
    refresh,
    replaceViewed,
  }
}
