import { useCallback, useEffect, useState } from 'react'
import { getChanges } from '@/changes/changes-api'
import { followThreads } from '@/frame/follow-review'
import { followStatus } from '@/frame/follow-status'
import type { ChangesFeed } from './changes-feed'
import type { FeedState } from './feed-state'

const AWAY_CODE = 'Unavailable'

function isAway(error: unknown): boolean {
  return error instanceof Error && Reflect.get(error, 'code') === AWAY_CODE
}

function unread(folderId: string): FeedState {
  return { folderId, status: null, failed: false, away: false }
}

function load(folderId: string, set: (update: (previous: FeedState) => FeedState) => void) {
  const watch = { cancelled: false }
  getChanges(folderId).then(
    (status) => {
      if (!watch.cancelled) set(() => ({ folderId, status, failed: false, away: false }))
    },
    (error: unknown) => {
      const away = isAway(error)
      if (!watch.cancelled)
        set((previous) => ({ ...keptFor(previous, folderId), failed: true, away }))
    },
  )
  return () => {
    watch.cancelled = true
  }
}

function keptFor(state: FeedState, folderId: string): FeedState {
  return state.folderId === folderId ? state : unread(folderId)
}

export function useChanges(folderId: string): ChangesFeed {
  const [state, setState] = useState<FeedState>(() => unread(folderId))
  const [round, setRound] = useState(0)
  const refresh = useCallback(() => setRound((value) => value + 1), [])

  useEffect(() => load(folderId, setState), [folderId, round])
  useEffect(() => followThreads(refresh), [refresh])
  useEffect(() => followStatus(folderId, refresh), [folderId, refresh])

  const { status, failed, away } = keptFor(state, folderId)
  return { status, failed, away, refresh }
}
