import { MagnifyingGlass as Search } from '@phosphor-icons/react'
import type React from 'react'
import { Input } from '@/components/ui/input'
import type { TreeSearch } from '@/features/file-explorer/hooks/search/tree-search'

interface FileExplorerSearchInputProps {
  search: TreeSearch
  onNavigateMatch: (direction: 1 | -1) => void
  onClose: () => void
}

export function FileExplorerSearchInput({
  search,
  onNavigateMatch,
  onClose,
}: FileExplorerSearchInputProps) {
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key !== 'Escape' && e.key !== 'Enter') return
    e.preventDefault()
    e.stopPropagation()
    if (e.key === 'Escape') return onClose()
    onNavigateMatch(e.shiftKey ? -1 : 1)
  }

  return (
    <span className="relative flex min-w-0 flex-1 items-center">
      <Search
        aria-hidden="true"
        className="pointer-events-none absolute start-2.5 z-10 size-3.5 text-muted-foreground/72"
      />
      <Input
        nativeInput
        ref={search.inputRef}
        value={search.query}
        onChange={(e) => search.setQuery(e.target.value)}
        size="sm"
        placeholder="Search"
        className="ps-5"
        name="file-tree-filter"
        aria-label="Filter files in tree"
        aria-controls="file-tree-results"
        autoCapitalize="none"
        autoComplete="off"
        autoCorrect="off"
        spellCheck="false"
        onKeyDown={handleKeyDown}
      />
    </span>
  )
}
