import type { ChangesStatus } from './changes-status'
import type { ViewedMarks } from '@/changes/viewed/viewed-marks'

export interface FeedState {
  folderId: string | null
  status: ChangesStatus | null
  viewed: ViewedMarks
  failed: boolean
}
