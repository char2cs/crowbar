import type { FilePosition } from './file-position'
import type { ListedFile } from './listed-file'

export interface FilePage {
  files: ListedFile[]
  next: FilePosition | null
}
