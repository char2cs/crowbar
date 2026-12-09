import { getReviewOutline } from '../api/review-window-api'
import type { FileOutline } from '../types/file-outline'
import type { UseReviewOutlineResult } from '../types/use-review-outline-result'
import { useScopedRead } from './use-scoped-read'

const EMPTY_OUTLINE: FileOutline[] = []

export function useReviewOutline(wsId: string | null, commit?: string): UseReviewOutlineResult {
  const { value, loaded, failed } = useScopedRead(wsId, commit, getReviewOutline, EMPTY_OUTLINE)
  return { outline: value, loaded, failed }
}
