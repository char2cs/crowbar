import type { Problem } from '@/lib/errors/problem/problem'

export type Frame =
  | { t: 'ready'; epoch: string }
  | {
      t: 'entity'
      scope: string
      kind: string
      id: string
      v?: number
      data?: unknown
      gone?: true
    }
  | { t: 'synced'; scope: string; seq?: number; unread?: string[] }
  | { t: 'row'; scope: string; row: Record<string, unknown>; from?: number }
  | { t: 'delta'; scope: string; delta: Record<string, unknown> }
  | { t: 'signal'; scope: string; kind: string; id?: string; data?: unknown }
  | {
      t: 'closed'
      scope: string
      reason: 'resync' | 'deleted' | 'refused'
      seq?: number
      problem?: Problem
    }
  | { t: 'error'; problem: Problem }
