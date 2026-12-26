import type { FileOutline } from '@/review/file/file-outline'

export interface UseReviewOutlineResult {
  outline: FileOutline[]
  loaded: boolean
  failed: boolean
}
