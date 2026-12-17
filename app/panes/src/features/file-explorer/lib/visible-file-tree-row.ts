import type { FileEntry } from '@/features/file-system/types/file-entry'

export interface VisibleFileTreeRow {
  file: FileEntry
  depth: number
  isExpanded: boolean
  displayName?: string
}
