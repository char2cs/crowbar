import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatInput } from '@/features/agent/chat/input/chat-input'
import type { ChatState } from '@/features/agent/chat/chat-state'

export interface PartProps {
  props: AgentChatViewProps
  state: ChatState
  input: ChatInput
}
