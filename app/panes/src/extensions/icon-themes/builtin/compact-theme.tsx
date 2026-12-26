import { File, Folder, FolderOpen } from '@phosphor-icons/react'
import type { IconThemeDefinition } from '@/extensions/icon-themes/icon-theme-definition'
import type { FileIconKind } from '@/extensions/icon-themes/file-icon-kind'

export const compactIconTheme: IconThemeDefinition = {
  id: 'compact',
  name: 'Compact',
  description: 'Smaller, space-efficient icons',
  getFileIcon: (_fileName: string, kind: FileIconKind) => {
    if (kind !== 'file') {
      const Icon = kind === 'folder-open' ? FolderOpen : Folder
      return { component: <Icon strokeWidth={2} /> }
    }
    return { component: <File strokeWidth={2} /> }
  },
}
