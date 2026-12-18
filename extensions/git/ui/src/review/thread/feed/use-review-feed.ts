import { events } from '@crowbar/pane-sdk'
import { useCallback, useEffect, useState } from 'react'
import { deliverRead } from '@/review/read/deliver-read'
import { REVIEW_CHANGED_EVENT } from '@/review/read/review-changed-event'
import { loadedSink } from '@/review/read/loaded-sink'
import type { ReadSink } from '@/review/read/read-sink'
import type { ReviewFeed } from './review-feed'

function followFeed<T>(
  wsId: string,
  read: (wsId: string) => Promise<T>,
  sink: ReadSink<T>,
): () => void {
  const watch = { cancelled: false }
  const load = () => void deliverRead(read(wsId), sink, watch)
  load()
  const stop = events.on(REVIEW_CHANGED_EVENT, load)
  return () => {
    watch.cancelled = true
    stop()
  }
}

export function useReviewFeed<T>(
  wsId: string,
  read: (wsId: string) => Promise<T>,
  empty: T,
): ReviewFeed<T> {
  const [value, setValue] = useState<T>(empty)
  const [loaded, setLoaded] = useState(false)
  const [failed, setFailed] = useState(false)
  const [prevWsId, setPrevWsId] = useState(wsId)
  if (prevWsId !== wsId) {
    setPrevWsId(wsId)
    setValue(empty)
    setLoaded(false)
    setFailed(false)
  }

  useEffect(
    () =>
      followFeed(
        wsId,
        read,
        loadedSink(
          setValue,
          () => {
            setLoaded(true)
            setFailed(false)
          },
          () => setFailed(true),
        ),
      ),
    [wsId, read],
  )

  const replace = useCallback((next: T) => setValue(next), [])
  return { value, loaded, failed, replace }
}
