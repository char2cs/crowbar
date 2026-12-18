import type { DiscardRisk } from './discard-risk'

export type DiscardLoad =
  { status: 'loading' } | { status: 'ready'; risk: DiscardRisk } | { status: 'failed' }
