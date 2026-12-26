import type { AgentTerminalAnswer } from '@/core/entities/wire/chat/agent-terminal-answer'

export interface AgentTerminalWait {
  kind: string
  answers?: AgentTerminalAnswer[]
}
