import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'

export interface DisplayRow {
  id: string
  members?: string[]
  earlier?: string[]
  before?: EarlierWork
  until?: string
  open?: true
}
