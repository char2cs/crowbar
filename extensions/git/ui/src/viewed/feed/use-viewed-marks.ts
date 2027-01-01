import { useCallback, useEffect, useRef, useState } from 'react'
import { followComputer } from '@/frame/follow-computer'
import { followMarks } from '@/frame/follow-review'
import type { ViewedChange } from '@/viewed/viewed-change'
import type { ShownMarks } from './shown-marks'
import { NO_MARKS, ViewedFeed } from './viewed-feed'

interface FollowedMarks extends ShownMarks {
  change(change: ViewedChange): void
  refresh(): void
}

function followFeed(feed: ViewedFeed): () => void {
  void feed.read()
  const stopMarks = followMarks((changed) => feed.hear(changed))
  const stopComputer = followComputer(() => void feed.read())
  return () => {
    feed.stop()
    stopMarks()
    stopComputer()
  }
}

export function useViewedMarks(wsId: string): FollowedMarks {
  const [held, setHeld] = useState({ wsId, shown: NO_MARKS })
  const feed = useRef<ViewedFeed | null>(null)

  useEffect(() => {
    feed.current = new ViewedFeed(wsId, (shown) => setHeld({ wsId, shown }))
    return followFeed(feed.current)
  }, [wsId])

  const change = useCallback((next: ViewedChange) => feed.current?.change(next), [])
  const refresh = useCallback(() => void feed.current?.read(), [])
  const shown = held.wsId === wsId ? held.shown : NO_MARKS
  return { ...shown, change, refresh }
}
