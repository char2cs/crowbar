import type { FileOutline } from './file-outline'

export interface UseReviewOutlineResult {
  outline: FileOutline[]
  loaded: boolean
  failed: boolean
}
