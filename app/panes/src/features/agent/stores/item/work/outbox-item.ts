import type { ProblemCode } from '@/lib/errors/problem/problem-code'

export interface OutboxItem {
  requestId: string
  wsId: string
  text: string
  state: 'queued' | 'sending' | 'failed'
  enteredAt?: string
  acked?: boolean
  error?: string
  code?: ProblemCode
  sameIdRetry?: boolean
  retractOnAck?: boolean
  retryOf?: string
  carried?: true
  provider?: string
  model?: string
  effort?: string
}
