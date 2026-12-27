import type { FilePart } from '@/listing/shape/file-part'
import { PieceList } from '@/review/piece/piece-list'
import { piecesOf } from '@/review/piece/pieces-of'
import { listed } from './listed'

function part(offset: number, oldStart: number, newStart: number): FilePart {
  return { offset, lines: 10, oldStart, newStart, context: 0, added: 5, removed: 5 }
}

export const LONG = listed('b.json', {
  parts: [part(0, 1, 1), part(10, 50, 100), part(20, 90, 200)],
})

const FILES = [listed('a.ts'), LONG, listed('c.ts')]

export function listWithLongFile(): PieceList {
  return new PieceList(FILES.flatMap((file) => piecesOf({ file, viewed: false })))
}
