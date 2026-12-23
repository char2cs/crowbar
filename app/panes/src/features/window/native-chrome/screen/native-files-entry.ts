export type NativeFilesEntry = {
  name: string
  path: string
  isDir: boolean
  isSymlink?: boolean
  ignored?: boolean
  git?: { letter: string; tone: string }
  children?: NativeFilesEntry[]
}
