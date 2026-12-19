import type { ReactNode } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/chat/agent-chat-view-props.ts
import type { AgentTerminalAnswer } from '@/features/agent/api/prompt/agent-terminal-answer'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
=======
import type { AgentTerminalAnswer } from '@/features/agent/api/prompt/agent-terminal-answer'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/chat/view/agent-chat-view-props.ts

export interface AgentChatViewProps {
  wsId: string
  chatId: string
  providerId: string
  providers: AgentProvider[]
  onTerminalSurface?: boolean
  switchDisabled?: boolean
  live: boolean
  canSend: boolean
  offline?: boolean
  connecting?: string
  active: boolean
  visible: boolean
  isActivePane: boolean
  onOpenTerminal(): void
  terminalWaiting?: boolean
  terminalWaitKind?: string
  terminalWaitAnswers?: AgentTerminalAnswer[]
  headerClearancePx?: number
  transcriptHeaderClearancePx?: number
  blankSignpost?: ReactNode
  provider: string
  model: string
  effort: string
  launchModel?: string
  selectionKnown?: boolean
  onSelectionChange(provider: string, model: string, effort: string): void
  presentation: ChatPresentation
  splitEnabled: boolean
  onSelectPresentation(next: ChatPresentation): void
}
