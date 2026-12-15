export type NativeFilesEntry = {
  name: string
  path: string
  isDir: boolean
  isSymlink?: boolean
  ignored?: boolean
  children?: NativeFilesEntry[]
}
