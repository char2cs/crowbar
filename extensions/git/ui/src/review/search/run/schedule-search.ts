import { searchReviewDiff } from '@/review/gitcall/review-window-api'
import type { DiffScope } from '@/review/file/diff-scope'
import type { SearchDiffOptions } from '@/review/search/model/search-diff-options'
import type { SearchState } from '@/review/search/model/search-state'

export const SEARCH_DEBOUNCE_MS = 200

const NO_ACTIVE_HIT = -1

export const IDLE_SEARCH: SearchState = {
  result: { hits: [], truncated: false },
  error: null,
  searching: false,
  activeIndex: NO_ACTIVE_HIT,
}

const SEARCH_FAILED = 'Search failed'

interface SearchRequest {
  scope: DiffScope
  query: string
  options: SearchDiffOptions
}

function failureOf(reason: unknown): SearchState {
  const message = reason instanceof Error && reason.message ? reason.message : SEARCH_FAILED
  return { ...IDLE_SEARCH, error: message }
}

export function scheduleSearch(
  { scope, query, options }: SearchRequest,
  apply: (update: (previous: SearchState) => SearchState) => void,
): () => void {
  let cancelled = false
  const timer = setTimeout(() => {
    apply((previous) => ({ ...previous, searching: true }))
    searchReviewDiff(scope, query, options)
      .then((result) => !cancelled && apply(() => ({ ...IDLE_SEARCH, result })))
      .catch((error: unknown) => !cancelled && apply(() => failureOf(error)))
  }, SEARCH_DEBOUNCE_MS)
  return () => {
    cancelled = true
    clearTimeout(timer)
  }
}
