import { events } from '@crowbar/pane-sdk'
import { useCallback, useEffect, useState } from 'react'

const REVIEW_CHANGED_EVENT = 'git.review-changed'

export interface ReviewFeed<T> {
  value: T
  loaded: boolean
  replace: (next: T) => void
}

export function useReviewFeed<T>(
  wsId: string,
  read: (wsId: string) => Promise<T>,
  empty: T,
): ReviewFeed<T> {
  const [value, setValue] = useState<T>(empty)
  const [loaded, setLoaded] = useState(false)
  const [prevWsId, setPrevWsId] = useState(wsId)
  if (prevWsId !== wsId) {
    setPrevWsId(wsId)
    setValue(empty)
    setLoaded(false)
  }

  useEffect(() => {
    let cancelled = false
    const load = () =>
      read(wsId)
        .then((next) => {
          if (cancelled) return
          setValue(next)
          setLoaded(true)
        })
        .catch(() => undefined)
    void load()
    const stop = events.on(REVIEW_CHANGED_EVENT, () => void load())
    return () => {
      cancelled = true
      stop()
    }
  }, [wsId, read])

  const replace = useCallback((next: T) => setValue(next), [])
  return { value, loaded, replace }
}
