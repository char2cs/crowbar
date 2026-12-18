import { File, Folder, FolderOpen } from '@phosphor-icons/react'
import type {
  FileIconKind,
  IconThemeDefinition,
} from '@/extensions/icon-themes/icon-theme-definition'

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
