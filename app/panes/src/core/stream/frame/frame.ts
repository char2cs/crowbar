import type { Problem } from '@/lib/errors/problem/problem'

type EntityKind =
  | 'project'
  | 'repo'
  | 'workspace'
  | 'chat'
  | 'folder'
  | 'tree'
  | 'operation'
  | 'review_thread'
  | 'telemetry'
  | 'presence'

export type Frame =
  | { t: 'ready'; epoch: string }
  | {
      t: 'entity'
      scope: string
      kind: EntityKind
      id: string
      v: number
      data?: unknown
      gone?: true
    }
  | { t: 'synced'; scope: string; seq?: number; unread?: string[] }
  | { t: 'row'; scope: string; row: Record<string, unknown>; from?: number }
  | { t: 'delta'; scope: string; delta: Record<string, unknown> }
  | { t: 'signal'; scope: string; kind: string; data?: unknown }
  | {
      t: 'closed'
      scope: string
      reason: 'resync' | 'deleted' | 'refused'
      seq?: number
      problem?: Problem
    }
  | { t: 'error'; problem: Problem }
