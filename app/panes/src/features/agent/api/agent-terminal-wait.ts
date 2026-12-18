import type { AgentTerminalAnswer } from '@/features/agent/api/agent-terminal-answer'

export interface AgentTerminalWait {
  kind: string
  answers?: AgentTerminalAnswer[]
}
