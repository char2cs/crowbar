import type { SearchState } from '@/review/search/model/search-state'

interface SearchStatusProps {
  query: string
  state: SearchState
}

function textOf({ result, searching }: SearchState): string {
  const count = result.hits.length
  if (searching) return 'Searching…'
  if (result.truncated) return `Showing the first ${count} matches`
  if (count === 0) return 'No matches'
  return `${count} ${count === 1 ? 'match' : 'matches'}`
}

export function SearchStatus({ query, state }: SearchStatusProps) {
  if (state.error) {
    return (
      <p role="alert" className="rv-error">
        {state.error}
      </p>
    )
  }
  if (query === '') return null
  return <p className="rv-muted">{textOf(state)}</p>
}
