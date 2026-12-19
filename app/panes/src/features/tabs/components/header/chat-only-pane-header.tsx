import { BOTTOM_PANE_ID } from '@/features/panes/constants/pane'
import { usePaneTopRowEdges } from '../../hooks/bar/use-pane-top-row-edges'
import { useSettingsStore } from '@/features/settings/store'
<<<<<<< HEAD:app/panes/src/features/tabs/components/header/chat-only-pane-header.tsx
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { ChatHeaderSlot } from '@/features/agent/hooks/pane/chat-header-slot'
=======
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { ChatHeaderSlot } from '@/features/agent/hooks/pane/chat-header-slot'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/tabs/components/chat-only-pane-header.tsx
import { ChatThreadHeader } from './chat-thread-header'
import { togglePaneEditor } from '@/features/panes/lib/action/pane-command-actions'
import { OpenEditorButton } from '../control/open-editor-button'
import { PaneTopRow } from './pane-top-row'

interface ChatOnlyPaneHeaderProps {
  pane: PaneGroup
  wsId: string | null
}

export function ChatOnlyPaneHeader({ pane, wsId }: ChatOnlyPaneHeaderProps) {
  const sidebarPosition = useSettingsStore((s) => s.settings.sidebarPosition)
  const { rowRef, isAtLeftEdge, isAtTopEdge } = usePaneTopRowEdges(sidebarPosition)
  const isBottomPane = pane.id === BOTTOM_PANE_ID

  return (
    <PaneTopRow
      rowRef={rowRef}
      paneId={pane.id}
      isBottomPane={isBottomPane}
      isAtLeftEdge={isAtLeftEdge}
      isAtTopEdge={isAtTopEdge}
      variant="chat-blur"
      overlay
    >
      <ChatThreadHeader chatId={pane.chatId ?? ''} wsId={wsId} className="h-full min-w-0 flex-1" />
      <OpenEditorButton wsId={wsId} onOpen={() => togglePaneEditor(pane.id)} />
      <ChatHeaderSlot />
    </PaneTopRow>
  )
}
