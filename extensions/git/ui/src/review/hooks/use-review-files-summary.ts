import { useEffect, useState } from 'react'
import { getReviewFiles } from '../api/review-api'
import type { GitDiff } from '../types/git-types'
import { reviewFilesSummaryToChangedFiles } from '../utils/review-file-summary-to-git-diff'

export interface UseReviewFilesSummaryResult {
  files: GitDiff[]
  loaded: boolean
}

const EMPTY_FILES: GitDiff[] = []

export function useReviewFilesSummary(
  wsId: string | null,
  commit?: string,
): UseReviewFilesSummaryResult {
  const [files, setFiles] = useState<GitDiff[]>(EMPTY_FILES)
  const [loaded, setLoaded] = useState(false)

  const scopeKey = `${wsId ?? ''}\u0000${commit ?? ''}`
  const [prevScope, setPrevScope] = useState(scopeKey)
  if (prevScope !== scopeKey) {
    setPrevScope(scopeKey)
    setLoaded(false)
    setFiles(EMPTY_FILES)
  }

  useEffect(() => {
    if (!wsId) return
    let cancelled = false
    getReviewFiles({ wsId, commit })
      .then((summary) => {
        if (cancelled) return
        setFiles(reviewFilesSummaryToChangedFiles(summary))
        setLoaded(true)
      })
      .catch(() => undefined)
    return () => {
      cancelled = true
    }
  }, [wsId, commit])

  return { files, loaded }
}
