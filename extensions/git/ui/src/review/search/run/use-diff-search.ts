import { useCallback, useEffect, useState } from 'react'
import type { DiffScope } from '@/review/file/diff-scope'
import type { SearchHit } from '@/review/search/model/search-hit'
import { IDLE_SEARCH, scheduleSearch } from './schedule-search'
import type { SearchState } from '@/review/search/model/search-state'
import type { SearchStep } from '@/review/search/model/search-step'

interface Toggles {
  regex: boolean
  caseSensitive: boolean
}

function nextIndex(active: number, count: number, step: SearchStep): number {
  if (active < 0) return step === 1 ? 0 : count - 1
  return (active + step + count) % count
}

export function useDiffSearch(
  scope: DiffScope,
  limit: number | undefined,
  onSelectHit: (hit: SearchHit) => void,
) {
  const [query, setQuery] = useState('')
  const [toggles, setToggles] = useState<Toggles>({ regex: false, caseSensitive: false })
  const [state, setState] = useState<SearchState>(IDLE_SEARCH)
  const { wsId, commit } = scope

  useEffect(() => {
    if (query === '') return setState(IDLE_SEARCH)
    return scheduleSearch(
      { scope: { wsId, commit }, query, options: { ...toggles, limit } },
      setState,
    )
  }, [wsId, commit, query, toggles, limit])

  const hits = state.result.hits
  const selectAt = useCallback(
    (index: number) => {
      setState((previous) => ({ ...previous, activeIndex: index }))
      onSelectHit(hits[index])
    },
    [hits, onSelectHit],
  )
  const move = useCallback(
    (step: SearchStep) => {
      if (hits.length > 0) selectAt(nextIndex(state.activeIndex, hits.length, step))
    },
    [hits.length, selectAt, state.activeIndex],
  )
  const toggle = useCallback(
    (name: keyof Toggles) => setToggles((previous) => ({ ...previous, [name]: !previous[name] })),
    [],
  )

  return { query, setQuery, toggles, toggle, state, hits, selectAt, move }
}
