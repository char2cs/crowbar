import { Folder, FolderOpen } from '@phosphor-icons/react'
import { materialIconSvg } from './material-icons'
import type { IconThemeDefinition } from '@/extensions/icon-themes/icon-theme-definition'
import type { FileIconKind } from '@/extensions/icon-themes/file-icon-kind'

export const colorfulMaterialIconTheme: IconThemeDefinition = {
  id: 'colorful-material',
  name: 'Colorful Material Icons',
  description: 'Material Design file icons with original colors',
  getFileIcon: (fileName: string, kind: FileIconKind) => {
    if (kind !== 'file') {
      const Icon = kind === 'folder-open' ? FolderOpen : Folder
      return { component: <Icon weight="fill" color="#f2c14e" /> }
    }
    const svg = materialIconSvg(fileName)
    return svg ? { svg } : {}
  },
}
