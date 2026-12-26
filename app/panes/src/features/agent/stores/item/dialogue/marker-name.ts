import type { MarkerKind } from '@/features/agent/api/row/marker-kind'

export type MarkerName =
  MarkerKind | 'turn_interrupted' | 'turn_failed' | 'session_lost' | 'runner_exited' | 'move'
