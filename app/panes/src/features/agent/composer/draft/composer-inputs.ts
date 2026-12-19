import type { AgentTerminalWait } from '@/features/agent/api/prompt/agent-terminal-wait'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'

export interface ComposerInputs {
  live: boolean
  offline?: boolean
  submitUnavailable: boolean
  terminalWait?: AgentTerminalWait
  compacting: boolean
  asks: AskItem[]
  feedError?: string
}
