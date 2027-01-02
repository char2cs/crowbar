import { useState, type ReactNode } from 'react'
import {
  createParsedMessages,
  ParsedMessagesContext,
} from '@/features/agent/transcript/plate/parsed-messages'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { useFeedError } from '@/features/agent/hooks/chat/use-chat-feed'
import type { TranscriptScrollPosition } from '@/features/agent/hooks/transcript/transcript-scroll-position'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import { JumpToLatest } from '@/features/agent/transcript/jump-to-latest'
import { useTranscriptFeed } from '@/features/agent/transcript/hooks/use-transcript-feed'
import { useTranscriptLayout } from '@/features/agent/transcript/hooks/use-transcript-layout'
import { ReadOnContext } from '@/features/agent/transcript/hooks/pin/read-on-context'
import { useRowNotices } from '@/features/agent/transcript/hooks/use-row-notices'
import { ScrollFrame } from '@/features/agent/transcript/scroll-frame'
import type { RowActions } from '@/features/agent/transcript/rows/row-actions'
import { TranscriptRows } from '@/features/agent/transcript/transcript-rows'
import { TranscriptStatus } from '@/features/agent/transcript/transcript-status'

interface AgentTranscriptProps {
  chatId: string
  providers: AgentProvider[]
  status?: ChatFeed['status']
  working: boolean
  tail?: ReactNode
  onOpenTerminal: () => void
  promptActions: RowActions
  dockHeight?: number
  visible?: boolean
  initialScrollPosition?: TranscriptScrollPosition | null
  onScrollPositionChange?: (position: TranscriptScrollPosition) => void
  headerClearancePx?: number
}

function jumpToLatest(anchor: ReturnType<typeof useTranscriptFeed>['scroll']['anchor']) {
  anchor.stick()
  anchor.notifyReflow()
}

export function AgentTranscript(props: AgentTranscriptProps) {
  const { chatId } = props
  const feed = useTranscriptFeed(props)
  const layout = useTranscriptLayout({ ...props, feed })
  const { model, scroll } = feed
  const refusal = useFeedError(chatId)
  const [parsedMessages] = useState(createParsedMessages)
  const notices = useRowNotices(model)
  return (
    <ScrollFrame anchor={scroll.anchor} floor={layout.floor} released={feed.released}>
      <TranscriptStatus
        chatId={chatId}
        status={props.status}
        empty={layout.empty}
        refusal={refusal}
        onOpenTerminal={props.onOpenTerminal}
      />
      <ParsedMessagesContext.Provider value={parsedMessages}>
        <ReadOnContext.Provider value={scroll.anchor.letGo}>
          {!layout.empty && (
            <TranscriptRows
              chatId={chatId}
              model={model}
              virtualizer={layout.virtualizer}
              providers={props.providers}
              actions={props.promptActions}
              handover={feed.handover}
              notices={notices}
            />
          )}
        </ReadOnContext.Provider>
      </ParsedMessagesContext.Provider>
      {props.tail}
      {feed.away && !layout.empty && props.visible !== false && (
        <JumpToLatest onJump={() => jumpToLatest(scroll.anchor)} />
      )}
    </ScrollFrame>
  )
}
