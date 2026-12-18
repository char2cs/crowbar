import type { DiffLayout } from '@/review/tab/diff-layout'
import type { FileReveal } from '@/review/scroll/file-reveal'
import type { ReviewView } from '@/review/pane/review-view'

export interface ReviewSession {
  wsId: string | null
  view: ReviewView
  diffStyle: DiffLayout
  active: boolean
  reveal?: FileReveal
}
