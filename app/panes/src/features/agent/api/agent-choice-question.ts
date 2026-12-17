import type { AgentChoiceOption } from '@/features/agent/api/agent-choice-option'

export interface AgentChoiceQuestion {
  id: string
  title?: string
  text?: string
  multi?: boolean
  options: AgentChoiceOption[]
}
