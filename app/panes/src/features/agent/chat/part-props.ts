import type { AgentChatViewProps } from '@/features/agent/chat/chat-view-props'
import type { ChatInput } from '@/features/agent/chat/use-chat-input'
import type { ChatState } from '@/features/agent/chat/use-chat-state'

export interface PartProps {
  props: AgentChatViewProps
  state: ChatState
  input: ChatInput
}
