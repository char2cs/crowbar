import type { FilePart } from '@/listing/shape/file-part'
import { pathOfPiece } from './pieces-of'
import type { ReviewThread } from '@/review/thread/review-thread'
import type { PiecePlace } from './piece-place'
import type { ReviewPiece } from './review-piece'

function startOf({ oldStart, newStart }: FilePart, side: ReviewThread['side']): number {
  return side === 'old' ? oldStart : newStart
}

export class PieceList {
  private readonly starts = new Map<string, number>()

  constructor(readonly pieces: readonly ReviewPiece[]) {
    pieces.forEach(({ file, number }, at) => {
      if (number === 1) this.starts.set(file.path, at)
    })
  }

  indexOf(id: string): number | undefined {
    const start = this.starts.get(pathOfPiece(id))
    if (start === undefined) return undefined
    const { count } = this.pieces[start]
    const at = this.pieces.slice(start, start + count).findIndex((piece) => piece.id === id)
    return at < 0 ? undefined : start + at
  }

  get(id: string): ReviewPiece | undefined {
    const index = this.indexOf(id)
    return index === undefined ? undefined : this.pieces[index]
  }

  at({ path, line }: PiecePlace): ReviewPiece | undefined {
    const start = this.starts.get(path)
    if (start === undefined) return undefined
    const first = this.pieces[start]
    if (!line) return first
    const holds = ({ part }: ReviewPiece) => !part || startOf(part, line.side) <= line.number
    return (
      this.pieces
        .slice(start, start + first.count)
        .filter(holds)
        .at(-1) ?? first
    )
  }
}
