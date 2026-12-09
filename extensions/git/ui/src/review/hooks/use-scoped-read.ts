import { useEffect, useState } from 'react'
import { deliverRead } from '../lib/deliver-read'
import { loadedSink } from '../lib/loaded-sink'
import type { DiffScope } from '../types/diff-scope'
import type { ReadSink } from '../types/read-sink'

interface ScopedRead<T> {
  value: T
  loaded: boolean
}

function followScope<T>(
  scope: DiffScope | null,
  read: (scope: DiffScope) => Promise<T>,
  sink: ReadSink<T>,
): () => void {
  const watch = { cancelled: false }
  if (scope) void deliverRead(read(scope), sink, watch)
  return () => {
    watch.cancelled = true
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

  const scopeKey = `${wsId ?? ''}\u0000${commit ?? ''}`
  const [prevScope, setPrevScope] = useState(scopeKey)
  if (prevScope !== scopeKey) {
    setPrevScope(scopeKey)
    setValue(empty)
    setLoaded(false)
  }

  useEffect(
    () =>
      followScope(
        wsId ? { wsId, commit } : null,
        read,
        loadedSink(setValue, () => setLoaded(true)),
      ),
    [wsId, commit, read],
  )

  return { value, loaded }
}
