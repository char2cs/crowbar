import type { FileIconKind } from '@/extensions/icon-themes/file-icon-kind'
import type { FileIconResult } from '@/extensions/icon-themes/file-icon-result'

export interface IconThemeDefinition {
  id: string
  name: string
  description?: string
  category?: string
  getFileIcon(fileName: string, kind: FileIconKind): FileIconResult
}
