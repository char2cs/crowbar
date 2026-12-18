import type { FileIconResult } from '@/extensions/icon-themes/file-icon-result'

export type FileIconKind = 'file' | 'folder' | 'folder-open'

export interface IconThemeDefinition {
  id: string
  name: string
  description?: string
  category?: string
  getFileIcon(fileName: string, kind: FileIconKind): FileIconResult
}
