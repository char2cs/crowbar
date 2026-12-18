import type { FileIconResult } from '@/extensions/icon-themes/file-icon-result'

export interface IconThemeDefinition {
  id: string
  name: string
  description?: string
  category?: string
  getFileIcon(
    fileName: string,
    isDir: boolean,
    isExpanded?: boolean,
    isSymlink?: boolean,
  ): FileIconResult
}
