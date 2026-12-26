import type React from 'react'
import { SidebarHeader } from '@/components/ui/sidebar/sidebar-header'
import type { TreeSearch } from '@/features/file-explorer/hooks/tree-search'
import { FileExplorerFilterMenu } from './file-explorer-filter-menu'
import { FileExplorerSearchInput } from './file-explorer-search-input'

const stopPropagation = (e: React.SyntheticEvent) => e.stopPropagation()

export function FileExplorerSearchHeader({
  search,
  onNavigateMatch,
  onClose,
}: {
  search: TreeSearch
  onNavigateMatch: (direction: 1 | -1) => void
  onClose: () => void
}) {
  return (
    <SidebarHeader onClick={stopPropagation} onMouseDown={stopPropagation}>
      <div className="flex items-stretch gap-1.5">
        <FileExplorerSearchInput
          search={search}
          onNavigateMatch={onNavigateMatch}
          onClose={onClose}
        />
        <FileExplorerFilterMenu />
      </div>
    </SidebarHeader>
  )
}
