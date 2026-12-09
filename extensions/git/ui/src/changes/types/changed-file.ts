import type { ChangedStatus } from './changed-status'

export interface ChangedFile {
  path: string
  status: ChangedStatus
  added: number
  deleted: number
  signature: string
}
