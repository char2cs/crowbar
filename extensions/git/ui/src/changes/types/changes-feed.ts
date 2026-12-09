import type { ChangesStatus } from './changes-status'
import type { ViewedMarks } from './viewed-marks'

export interface ChangesFeed {
  status: ChangesStatus | null
  viewed: ViewedMarks
  failed: boolean
  refresh(): void
  replaceViewed(viewed: ViewedMarks): void
}
