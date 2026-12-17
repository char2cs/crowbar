import type { FileEntry } from '@/features/file-system/types/file-entry'

export interface FilterFileTreeForSearchResult {
  files: FileEntry[]
  expandedPaths: Set<string>
  matchedPaths: Set<string>
  orderedMatchedPaths: string[]
  matchCount: number
}
