import type { DiffLayout } from '../components/diff-layout'
import type { FileReveal } from '../components/file-reveal'
import type { ReviewView } from '../components/review-view'

export interface ReviewSession {
  wsId: string | null
  view: ReviewView
  diffStyle: DiffLayout
  active: boolean
  reveal?: FileReveal
}
