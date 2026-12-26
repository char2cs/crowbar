import type { DiffLineAnnotation } from '@pierre/diffs'
import type { ReviewThread } from '@/review/thread/review-thread'

export type ReviewAnnotation = DiffLineAnnotation<ReviewThread>
