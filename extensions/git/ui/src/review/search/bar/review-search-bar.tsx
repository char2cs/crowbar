import type { SearchHit } from '@/review/search/model/search-hit'
import { SearchHitList } from './search-hit-list'
import { SearchInput } from './search-input'
import { SearchStatus } from './search-status'
import { SearchToolbar } from './search-toolbar'
import { useDiffSearch } from '@/review/search/run/use-diff-search'

interface ReviewSearchBarProps {
  wsId: string
  commit?: string
  onSelectHit(hit: SearchHit): void
  onClose?(): void
  limit?: number
}

export function ReviewSearchBar({
  wsId,
  commit,
  onSelectHit,
  onClose,
  limit,
}: ReviewSearchBarProps) {
  const search = useDiffSearch({ wsId, commit }, limit, onSelectHit)
  const { state, hits, toggles } = search
  const position = state.activeIndex >= 0 ? `${state.activeIndex + 1}/${hits.length}` : ''

  return (
    <search className="rv-search">
      <div className="rv-search-row">
        <SearchInput
          query={search.query}
          onQueryChange={search.setQuery}
          onMove={search.move}
          onClose={onClose}
        />
        <SearchToolbar
          position={position}
          hasHits={hits.length > 0}
          caseSensitive={toggles.caseSensitive}
          regex={toggles.regex}
          onMove={search.move}
          onToggleCase={() => search.toggle('caseSensitive')}
          onToggleRegex={() => search.toggle('regex')}
          onClose={onClose}
        />
      </div>
      <SearchStatus query={search.query} state={state} />
      <SearchHitList hits={hits} activeIndex={state.activeIndex} onSelect={search.selectAt} />
    </search>
  )
}
