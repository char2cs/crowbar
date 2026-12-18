import type { AgentTerminalAnswer } from '@/features/agent/api/prompt/agent-terminal-answer'

export interface AgentTerminalWait {
  kind: string
  answers?: AgentTerminalAnswer[]
}
