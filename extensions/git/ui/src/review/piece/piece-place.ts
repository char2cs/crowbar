import type { ReviewThread } from '@/review/thread/review-thread'

export interface PiecePlace {
  path: string
  line?: { number: number; side: ReviewThread['side'] }
}
