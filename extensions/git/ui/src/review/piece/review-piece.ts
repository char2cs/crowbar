import type { ListedFile } from '@/listing/listed-file'
import type { FilePart } from '@/listing/shape/file-part'

export interface ReviewPiece {
  id: string
  file: ListedFile
  viewed: boolean
  part?: FilePart
  number: number
  count: number
}
