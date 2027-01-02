import type { ChangesStatus } from './changes-status'

export interface ChangesFeed {
  status: ChangesStatus | null
  failed: boolean
  away: boolean
  refresh(): void
}
