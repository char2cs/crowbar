import { getReviewSubject } from '@/review/gitcall/review-api'
import { useScopedRead } from '@/review/read/use-scoped-read'
import type { ReviewSubject } from './review-subject'

const NO_SUBJECT: ReviewSubject = { title: '', branch: '', parent: null }

export function useReviewSubject(wsId: string): ReviewSubject {
  return useScopedRead(wsId, undefined, getReviewSubject, NO_SUBJECT).value
}
