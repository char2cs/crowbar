export const UPLOAD_STATUS = {
  uploading: 'uploading',
  done: 'done',
  bad: 'bad',
  waiting: 'waiting',
} as const

type Status = (typeof UPLOAD_STATUS)[keyof typeof UPLOAD_STATUS]

export interface Staged {
  id: number
  name: string
  bytes: number | null
  status: Status
  retry?(): void
  loaded?: number
  markdown?: string
  problem?: string
}
