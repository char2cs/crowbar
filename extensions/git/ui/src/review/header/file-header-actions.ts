import type { PiecePlace } from '@/review/piece/piece-place'
import type { ReviewPiece } from '@/review/piece/review-piece'

export interface FileHeaderActions {
  toggleViewed(piece: ReviewPiece): void
  reveal(place: PiecePlace): void
  retry(id: string): void
}
