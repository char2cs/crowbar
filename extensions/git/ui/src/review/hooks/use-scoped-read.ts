import { events } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'
import { deliverRead } from '../lib/deliver-read'
import { loadedSink } from '../lib/loaded-sink'
import { REVIEW_CHANGED_EVENT } from '../lib/review-changed-event'
import type { DiffScope } from '../types/diff-scope'
import type { ReadSink } from '../types/read-sink'

interface ScopedRead<T> {
  value: T
  loaded: boolean
  failed: boolean
}

function followScope<T>(
  scope: DiffScope | null,
  read: (scope: DiffScope) => Promise<T>,
  sink: ReadSink<T>,
): () => void {
  if (!scope) return () => undefined
  const watch = { cancelled: false }
  const load = () => void deliverRead(read(scope), sink, watch)
  load()
  const stop = events.on(REVIEW_CHANGED_EVENT, load)
  return () => {
    watch.cancelled = true
    stop()
  }
}

export function useScopedRead<T>(
  wsId: string | null,
  commit: string | undefined,
  read: (scope: DiffScope) => Promise<T>,
  empty: T,
): ScopedRead<T> {
  const [value, setValue] = useState<T>(empty)
  const [loaded, setLoaded] = useState(false)
  const [failed, setFailed] = useState(false)

  const scopeKey = `${wsId ?? ''}\u0000${commit ?? ''}`
  const [prevScope, setPrevScope] = useState(scopeKey)
  if (prevScope !== scopeKey) {
    setPrevScope(scopeKey)
    setValue(empty)
    setLoaded(false)
    setFailed(false)
  }

  useEffect(
    () =>
      followScope(
        wsId ? { wsId, commit } : null,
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
    [wsId, commit, read],
  )

  return { value, loaded, failed }
}
