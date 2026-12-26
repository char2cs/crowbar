import type { FileEntry } from '@/features/file-system/file-entry'

export interface VisibleFileTreeRow {
  file: FileEntry
  depth: number
  isExpanded: boolean
  displayName?: string
}
