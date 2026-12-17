import type { AgentTerminalWait } from '@/features/agent/api/agent-terminal-wait'
import type { AskItem } from '@/features/agent/stores/lib/ask-item'

export interface ComposerInputs {
  live: boolean
  offline?: boolean
  submitUnavailable: boolean
  terminalWait?: AgentTerminalWait
  compacting: boolean
  asks: AskItem[]
  feedError?: string
}
