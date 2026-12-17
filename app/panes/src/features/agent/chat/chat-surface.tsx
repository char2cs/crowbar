import { useState } from 'react'
import type { CSSProperties } from 'react'
import { DndScope } from '@/features/agent/chat/dnd-scope'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/chat-markdown-asset-provider'
import { ChatViewSwitch } from '@/features/agent/controls/chat-view-switch'
import type { AgentChatViewProps } from '@/features/agent/chat/agent-chat-view-props'
import { ChatBody } from '@/features/agent/chat/chat-body'
import type { PartProps } from '@/features/agent/chat/part-props'
import type { useDock } from '@/features/agent/chat/use-dock'

function surfaceStyle(props: AgentChatViewProps, dock: ReturnType<typeof useDock>) {
  return {
    '--agent-header-clearance': `${props.headerClearancePx ?? 0}px`,
    '--agent-transcript-header-clearance': `${props.transcriptHeaderClearancePx ?? 0}px`,
    '--agent-dock-h': `${Math.round(dock.dockHeight)}px`,
    '--agent-scrollbar-w': `${dock.scrollbarWidth}px`,
  } as CSSProperties
}

export function ChatSurface({ props, state, input }: PartProps) {
  const [surface, setSurface] = useState<HTMLElement | null>(null)
  const { provider } = state.view
  return (
    <DndScope>
      <ChatMarkdownAssetProvider wsId={props.wsId}>
        <section
          ref={setSurface}
          className="agent-chat chat"
          aria-label="Agent chat"
          style={surfaceStyle(props, state.blank.dock)}
        >
          <ChatViewSwitch
            presentation={props.presentation}
            splitEnabled={props.splitEnabled && provider?.hotswap === true}
            handoverBlocked={!provider?.hotswap && state.feed.facts.working}
            hasTerminal={provider?.hasTerminal !== false}
            onSelect={props.onSelectPresentation}
          />
          <ChatBody props={props} state={state} input={input} surface={surface} />
        </section>
      </ChatMarkdownAssetProvider>
    </DndScope>
  )
}
