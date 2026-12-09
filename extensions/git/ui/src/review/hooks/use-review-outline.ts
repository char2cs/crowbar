import { useEffect, useState } from 'react'
import { getReviewOutline, type FileOutline } from '../api/review-window-api'

export interface UseReviewOutlineResult {
  outline: FileOutline[]
  loaded: boolean
}

const EMPTY_OUTLINE: FileOutline[] = []

export function useReviewOutline(wsId: string | null, commit?: string): UseReviewOutlineResult {
  const [outline, setOutline] = useState<FileOutline[]>(EMPTY_OUTLINE)
  const [loaded, setLoaded] = useState(false)

  const scopeKey = `${wsId ?? ''}\u0000${commit ?? ''}`
  const [prevScope, setPrevScope] = useState(scopeKey)
  if (prevScope !== scopeKey) {
    setPrevScope(scopeKey)
    setOutline(EMPTY_OUTLINE)
    setLoaded(false)
  }

  useEffect(() => {
    if (!wsId) return
    let cancelled = false
    getReviewOutline({ wsId, commit })
      .then((next) => {
        if (cancelled) return
        setOutline(next)
        setLoaded(true)
      })
      .catch(() => undefined)
    return () => {
      cancelled = true
    }
  }, [wsId, commit])

  return { outline, loaded }
}
