<<<<<<< HEAD:app/panes/src/features/agent/stores/lib/outbox-item.ts
import type { ProblemCode } from '@/lib/errors/problem/problem-code'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
=======
import type { ProblemCode } from '@/lib/errors/problem/problem-code'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/stores/item/work/outbox-item.ts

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
  acceptsDuring: readonly PromptMoment[]
  provider?: string
  model?: string
  effort?: string
}
