import type React from 'react'
import { useEffect, useRef, useState } from 'react'
import { SearchPopover } from '@/components/ui/search/search-popover'
import { SEARCH_TOGGLE_ICONS } from '@/components/ui/search/search-toggle-icons'
import type { TerminalSearchBarProps } from './terminal-search-bar-props'
import type { TerminalSearchOptions } from './terminal-search-options'

const DEFAULT_OPTIONS: TerminalSearchOptions = {
  caseSensitive: false,
  wholeWord: false,
  regex: false,
}

const OPTION_DEFS = [
  { id: 'case-sensitive', key: 'caseSensitive', label: 'Match case' },
  { id: 'whole-word', key: 'wholeWord', label: 'Match whole word' },
  { id: 'regex', key: 'regex', label: 'Use regular expression' },
] as const

function toggleOptions(
  searchOptions: TerminalSearchOptions,
  toggleOption: (key: keyof TerminalSearchOptions) => void,
) {
  return OPTION_DEFS.map(({ id, key, label }) => ({
    id,
    label,
    icon: SEARCH_TOGGLE_ICONS[key],
    active: searchOptions[key],
    onToggle: () => toggleOption(key),
  }))
}

function matchLabel(term: string, current: number, total: number): string | null {
  if (!term) return null
  return total > 0 ? `${current}/${total}` : '0/0'
}

type SearchCallbacks = Pick<
  TerminalSearchBarProps,
  'isVisible' | 'onSearch' | 'onNext' | 'onPrevious' | 'onClose'
>

function useSelectOnShow({ isVisible }: Pick<SearchCallbacks, 'isVisible'>) {
  const inputRef = useRef<HTMLInputElement>(null)
  useEffect(() => {
    if (!isVisible) return
    inputRef.current?.focus()
    inputRef.current?.select()
  }, [isVisible])
  return inputRef
}

function useSearchModel(props: SearchCallbacks) {
  const { onSearch, onNext, onPrevious, onClose } = props
  const [searchTerm, setSearchTerm] = useState('')
  const [searchOptions, setSearchOptions] = useState(DEFAULT_OPTIONS)
  const inputRef = useSelectOnShow(props)

  const step = (navigate: SearchCallbacks['onNext']) => () => {
    if (searchTerm) navigate(searchTerm, searchOptions)
  }
  const next = step(onNext)
  const previous = step(onPrevious)
  const changeTerm = (term: string) => {
    setSearchTerm(term)
    onSearch(term, searchOptions)
  }
  const toggleOption = (key: keyof TerminalSearchOptions) => {
    const updated = { ...searchOptions, [key]: !searchOptions[key] }
    setSearchOptions(updated)
    if (searchTerm) onSearch(searchTerm, updated)
  }
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Escape') return onClose()
    if (e.key !== 'Enter') return
    if (e.shiftKey) return previous()
    next()
  }
  return {
    searchTerm,
    searchOptions,
    inputRef,
    next,
    previous,
    changeTerm,
    toggleOption,
    handleKeyDown,
  }
}

export function TerminalSearch(props: TerminalSearchBarProps) {
  const { isVisible, onClose, currentMatch, totalMatches } = props
  const model = useSearchModel(props)
  if (!isVisible) return null
  const { searchTerm, searchOptions, toggleOption } = model
  const options = toggleOptions(searchOptions, toggleOption)

  return (
    <div className="absolute top-2 right-2 z-30">
      <SearchPopover
        value={searchTerm}
        onChange={model.changeTerm}
        onKeyDown={model.handleKeyDown}
        onClose={onClose}
        placeholder="Find in terminal..."
        inputName="terminal-search"
        inputRef={model.inputRef}
        matchLabel={matchLabel(searchTerm, currentMatch, totalMatches)}
        onNext={model.next}
        onPrevious={model.previous}
        canNavigate={Boolean(searchTerm) && totalMatches > 0}
        options={options}
      />
    </div>
  )
}
