import type { ChangedStatus } from '@/changes/tree/status/changed-status'

export interface ChangedFile {
  path: string
  status: ChangedStatus
  added: number
  deleted: number
  signature: string
}
