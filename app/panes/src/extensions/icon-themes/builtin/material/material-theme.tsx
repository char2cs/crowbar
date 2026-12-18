import { Folder, FolderOpen } from '@phosphor-icons/react'
import type {
  FileIconKind,
  IconThemeDefinition,
} from '@/extensions/icon-themes/icon-theme-definition'
import { materialIconSvg } from './material-icons'

export const materialIconTheme: IconThemeDefinition = {
  id: 'material',
  name: 'Material Icons',
  description: 'Material Design file icons',
  getFileIcon: (fileName: string, kind: FileIconKind) => {
    if (kind !== 'file') {
      const Icon = kind === 'folder-open' ? FolderOpen : Folder
      return { component: <Icon /> }
    }
    const svg = materialIconSvg(fileName)
    if (!svg) return {}
    const svgContent = svg
      .replace(/fill="[^"]*"/g, 'fill="currentColor"')
      .replace(/stroke="[^"]*"/g, 'stroke="currentColor"')
    return { svg: svgContent }
  },
}
