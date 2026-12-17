import type { AgentTerminalWait } from '@/features/agent/api/agent-chat-reads'
import type { AskItem } from '@/features/agent/stores/lib/transcript-items'

export interface ComposerInputs {
  live: boolean
  offline?: boolean
  submitUnavailable: boolean
  terminalWait?: AgentTerminalWait
  compacting: boolean
  asks: AskItem[]
  feedError?: string
}
