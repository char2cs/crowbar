import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import type { AgentChoiceQuestion } from '@/features/agent/api/choice/agent-choice-question'

export interface AgentChoice {
  id: string
  turnId: string
  seq: number
  kind: string
  toolName?: string
  title?: string
  question?: string
  mode?: string
  multi?: boolean
  options: AgentChoiceOption[]
  questions?: AgentChoiceQuestion[]
  schema?: string
  pending: boolean
  answerable: boolean
  at: string
  resolvedAt?: string
  resolution?: string
  autoApproved?: boolean
  answeredOptionIds?: string[]
}
