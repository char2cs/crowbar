import { File, Folder, FolderOpen } from '@phosphor-icons/react'
import type { IconThemeDefinition } from '@/extensions/icon-themes/icon-theme-definition'
import type { FileIconKind } from '@/extensions/icon-themes/file-icon-kind'

export const noneIconTheme: IconThemeDefinition = {
  id: 'none',
  name: 'None',
  description: 'No file type icons — basic file and folder icons only',
  getFileIcon: (_fileName: string, kind: FileIconKind) => {
    if (kind !== 'file') {
      const Icon = kind === 'folder-open' ? FolderOpen : Folder
      return { component: <Icon /> }
    }
    return { component: <File /> }
  },
}
