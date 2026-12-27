import type { ListedFile } from '@/listing/listed-file'
import type { FilePart } from '@/listing/shape/file-part'
import type { ReviewPiece } from '@/review/piece/review-piece'
import { listed } from './listed'

export function onePiece(file: ListedFile): ReviewPiece {
  return { id: file.path, file, viewed: false, number: 1, count: 1 }
}

export function partPiece(part: FilePart, number: number, over: Partial<ListedFile> = {}) {
  return {
    ...onePiece(listed('long.json', over)),
    id: `long.json#${number}`,
    part,
    number,
    count: 3,
  }
}
