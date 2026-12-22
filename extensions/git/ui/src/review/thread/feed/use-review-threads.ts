import { listThreads } from '@/review/gitcall/review-api'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import { useReviewFeed } from './use-review-feed'

const NO_THREADS: ReviewThread[] = []

export function useReviewThreads(wsId: string): ReviewThread[] {
  return useReviewFeed(wsId, listThreads, NO_THREADS).value
}
