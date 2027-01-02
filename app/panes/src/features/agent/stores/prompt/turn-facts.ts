import type { PromptFact } from '@/features/agent/stores/prompt/prompt-fact'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import type { QueueHold } from '@/features/agent/stores/prompt/queue/queue-hold'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
import type { CallRound } from '@/features/agent/stores/fold/call-round'

export interface TurnFacts {
  running: { turnId: string; requestId?: string; startedAt: string; seq: number } | null
  prompts: Record<string, PromptFact>
  compacting: boolean
  ran: boolean
  openAsks: string[]
  decidedAsks: string[]
  liveSubagents: string[]
  shells: string[]
  subagentScopes: Record<string, string>
  pendingScopes: Record<string, { type?: string; title?: string }>
  plan: Record<string, PlanItem[]>
  stopping: string | null
  output: Record<string, true>
  traceless: Record<string, { requestId: string; marker: string }>
  efforts: Record<string, string>
  providers: Record<string, string>
  provider: string
  model: string
  models: Record<string, string>
  calls: Record<string, CallRound>
  queue: QueuedMessage[]
  hold: QueueHold | null
}
