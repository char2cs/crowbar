import { useEffect } from 'react'
import { AgentChatPane } from '@/features/agent/components/pane/agent-chat-pane'
import type { AgentChatPaneProps } from '@/features/agent/components/pane/agent-chat-pane-props'
import { AgentChatUnavailable } from '@/features/agent/components/pane/agent-chat-unavailable'
import { DraftChatPane } from '@/features/agent/components/pane/draft-chat-pane'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { pendingChatSurfaces } from '@/features/panes/stores/pending-chat-surfaces'
import { useChatPaneHost } from '@/features/hosts/lib/placement/host-resolve-cached'
import { useHostUnavailable } from '@/lib/host/availability/host-unavailability'

export function AgentChatPaneGate(props: AgentChatPaneProps) {
  const { paneId, wsId } = props
  const hostId = useChatPaneHost(wsId, props.chatId)
  const unavailable = useHostUnavailable({ wsId })
  useEffect(() => pendingChatSurfaces.getState().end(paneId), [paneId])

  if (hostId === null) return <AgentChatUnavailable reason={unavailable} />
  if (isDraftChatId(props.chatId)) {
    return (
      <DraftChatPane
        key={props.chatId}
        paneId={paneId}
        chatId={props.chatId}
        wsId={wsId}
        hostId={hostId}
        isActive={props.isActivePane}
        isVisible={props.isVisible}
        surface={props.draftSurface ?? 'pane'}
        belowOverlayHeader={props.belowOverlayHeader ?? false}
        onDismiss={props.onDismissDraft}
        onHeight={props.onDraftHeight}
      />
    )
  }
  return <AgentChatPane {...props} hostId={hostId} />
}
