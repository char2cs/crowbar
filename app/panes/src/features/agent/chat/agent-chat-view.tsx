import type { AgentChatViewProps } from '@/features/agent/chat/agent-chat-view-props'
import { ChatSurface } from '@/features/agent/chat/chat-surface'
import { useChatInput } from '@/features/agent/chat/use-chat-input'
import { useChatState } from '@/features/agent/chat/use-chat-state'

import '@/features/agent/styles/agent-chat.css'

export function AgentChatView(props: AgentChatViewProps) {
  const state = useChatState(props)
  const input = useChatInput(props, state)
  return <ChatSurface props={props} state={state} input={input} />
}
