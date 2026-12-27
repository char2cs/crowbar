import type { ReviewPiece } from './review-piece'

type ReviewFile = Pick<ReviewPiece, 'file' | 'viewed'>

const PART_MARK = '\u0000'

function idOf(path: string, number: number): string {
  return number === 1 ? path : `${path}${PART_MARK}${number}`
}

export function pathOfPiece(id: string): string {
  return id.split(PART_MARK, 1)[0]
}

export function piecesOf({ file, viewed }: ReviewFile): ReviewPiece[] {
  const parts = viewed ? [] : (file.parts ?? [])
  if (parts.length === 0) return [{ id: file.path, file, viewed, number: 1, count: 1 }]
  return parts.map((part, at) => ({
    id: idOf(file.path, at + 1),
    file,
    viewed,
    part,
    number: at + 1,
    count: parts.length,
  }))
}
