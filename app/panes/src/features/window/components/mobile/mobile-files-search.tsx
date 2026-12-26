import { MagnifyingGlassIcon, XCircleIcon } from '@phosphor-icons/react'

const SEARCH_ICON_SIZE = 17

interface MobileFilesSearchProps {
  query: string
  onQueryChange: (query: string) => void
}

export function MobileFilesSearch({ query, onQueryChange }: MobileFilesSearchProps) {
  return (
    <label className="flex h-[calc(--spacing(9)*var(--app-ui-scale,1))] items-center gap-2 rounded-[10px] bg-sidebar-element-idle px-2.5 text-muted-foreground">
      <MagnifyingGlassIcon aria-hidden="true" size={SEARCH_ICON_SIZE} />
      <input
        type="search"
        aria-label="Search files"
        placeholder="Search"
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        enterKeyHint="search"
        value={query}
        onChange={(e) => onQueryChange(e.target.value)}
        className="min-w-0 flex-1 bg-transparent text-[length:calc(17px*var(--app-ui-scale))] text-foreground outline-none placeholder:text-muted-foreground [&::-webkit-search-cancel-button]:hidden"
      />
      {query && (
        <button
          type="button"
          aria-label="Clear search"
          className="-mr-2.5 flex size-9 items-center justify-center"
          onClick={() => onQueryChange('')}
        >
          <XCircleIcon aria-hidden="true" size={SEARCH_ICON_SIZE} weight="fill" />
        </button>
      )}
    </label>
  )
}
