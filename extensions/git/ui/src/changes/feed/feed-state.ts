import type { ChangesStatus } from './changes-status'

export interface FeedState {
  folderId: string
  status: ChangesStatus | null
  failed: boolean
  away: boolean
}
