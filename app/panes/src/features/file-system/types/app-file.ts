export interface AppFile {
  path: string
  name: string
  isDirectory?: boolean
  isDir?: boolean
  isFile?: boolean
  isSymlink?: boolean
  symlinkTarget?: string
  children?: AppFile[]
  ignored?: boolean
  isRenaming?: boolean
  isEditing?: boolean
  isNewItem?: boolean
  gitStatus?: string
}
