import { MagnifyingGlass } from '@phosphor-icons/react'
import type { KeyboardEvent } from 'react'
import type { SearchStep } from '@/review/search/model/search-step'

interface SearchInputProps {
  query: string
  onQueryChange(query: string): void
  onMove(step: SearchStep): void
  onClose?(): void
}

function onSearchKey(event: KeyboardEvent, props: SearchInputProps): void {
  if (event.key === 'Enter') {
    event.preventDefault()
    props.onMove(event.shiftKey ? -1 : 1)
    return
  }
  if (event.key !== 'Escape' || !props.onClose) return
  event.preventDefault()
  props.onClose()
}

export function SearchInput(props: SearchInputProps) {
  return (
    <label className="rv-search-input">
      <MagnifyingGlass aria-hidden />
      <input
        type="search"
        autoFocus
        name="review-diff-search"
        aria-label="Find in diff"
        placeholder="Find in diff…"
        value={props.query}
        onChange={(event) => props.onQueryChange(event.target.value)}
        onKeyDown={(event) => onSearchKey(event, props)}
      />
    </label>
  )
}
