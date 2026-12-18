import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatInput } from '@/features/agent/chat/draft/chat-input'
import type { ChatState } from '@/features/agent/chat/state/chat-state'

export interface PartProps {
  props: AgentChatViewProps
  state: ChatState
  input: ChatInput
}
