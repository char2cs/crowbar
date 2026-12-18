import type { SearchHit } from '@/review/search/model/search-hit'
import { classNames } from '@/review/control/basic/class-names'

interface SearchHitListProps {
  hits: readonly SearchHit[]
  activeIndex: number
  onSelect(index: number): void
}

export function SearchHitList({ hits, activeIndex, onSelect }: SearchHitListProps) {
  if (hits.length === 0) return null
  return (
    <ul className="rv-search-hits">
      {hits.map((hit, index) => (
        <li key={`${hit.path}:${hit.side}:${hit.lineNumber}`}>
          <button
            type="button"
            aria-current={index === activeIndex ? true : undefined}
            onClick={() => onSelect(index)}
            className={classNames('rv-search-hit', index === activeIndex && 'rv-selected')}
          >
            <span className="rv-search-hit-path">{hit.path}</span>
            <span className="rv-muted">{hit.lineNumber}</span>
            <span className="rv-muted rv-mono rv-truncate">{hit.preview}</span>
          </button>
        </li>
      ))}
    </ul>
  )
}
