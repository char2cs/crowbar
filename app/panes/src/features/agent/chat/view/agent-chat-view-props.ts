import type { ReactNode } from 'react'
import type { AgentTerminalAnswer } from '@/core/entities/wire/chat/agent-terminal-answer'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ChatPresentation } from '@/features/settings/lib/chat-presentation'

export interface AgentChatViewProps {
  wsId: string
  chatId: string
  providerId: string
  providers: AgentProvider[]
  onTerminalSurface?: boolean
  switchDisabled?: boolean
  live: boolean
  canSend: boolean
  threadBlocked?: boolean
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
  terminalFoot?: HTMLElement | null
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
