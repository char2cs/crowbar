import { FileText, Folder, FolderOpen } from '@phosphor-icons/react'
import type { IconThemeDefinition } from '@/extensions/icon-themes/icon-theme-definition'
import type { FileIconKind } from '@/extensions/icon-themes/file-icon-kind'

export const classicIconTheme: IconThemeDefinition = {
  id: 'classic',
  name: 'Classic',
  description: 'Traditional file manager style icons',
  getFileIcon: (_fileName: string, kind: FileIconKind) => {
    if (kind !== 'file') {
      const Icon = kind === 'folder-open' ? FolderOpen : Folder
      return { component: <Icon strokeWidth={1.5} /> }
    }
    return { component: <FileText strokeWidth={1.5} /> }
  },
}
