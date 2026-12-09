import { listThreads } from '../api/review-api'
import type { ReviewThread } from '../types/review-thread'
import { useReviewFeed } from './use-review-feed'

const NO_THREADS: ReviewThread[] = []

export function useReviewThreads(wsId: string): ReviewThread[] {
  return useReviewFeed(wsId, listThreads, NO_THREADS).value
}
