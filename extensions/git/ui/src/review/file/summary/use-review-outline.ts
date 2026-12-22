import { getReviewOutline } from '@/review/gitcall/review-window-api'
import type { FileOutline } from '@/review/file/file-outline'
import type { UseReviewOutlineResult } from './use-review-outline-result'
import { useScopedRead } from '@/review/read/use-scoped-read'

const EMPTY_OUTLINE: FileOutline[] = []

export function useReviewOutline(wsId: string | null, commit?: string): UseReviewOutlineResult {
  const { value, loaded, failed } = useScopedRead(wsId, commit, getReviewOutline, EMPTY_OUTLINE)
  return { outline: value, loaded, failed }
}
