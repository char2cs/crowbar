import { useEffect } from 'react'
import { useStore } from 'zustand'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'
import { withThreadNames } from '@/features/agent/composer/plate/attachments/link/thread-ref'
import { AgentChatPaneGate } from '@/features/agent/pane/agent-chat-pane-gate'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import {
  detachedWorkspaceStore,
  getOrCreateWorkspaceStore,
  setActiveWorkspaceId,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { useShellDraws } from '@/lib/shell/sheet/shell-sheets'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { ChatPaneHeader, useThreadChips } from './chat-pane-header'
import { chatSession } from './chat-session'
import { placeDraft } from './draft/place-draft'
import { WindowGrip } from '../window/window-grip'

const TOGGLE_IDE = 'panes.toggleEditor'
const DISMISS_NEW_THREAD = 'newThread.dismiss'

type HostClient = Pick<
  PaneClient,
  | 'setTitle'
  | 'setParams'
  | 'runCommand'
  | 'slotAction'
  | 'setHeight'
  | 'threadChips'
  | 'onThreadChips'
  | 'moveWindow'
  | 'closeWindow'
>

export function ChatPaneHost({ client }: { client: HostClient }) {
  const chatId = useStore(chatSession, (s) => s.chatId)
  const active = useStore(chatSession, (s) => s.active)
  const surface = useStore(chatSession, (s) => s.surface)
  const wsId = usePaneWorkspace(chatId)
  const isHeaderDrawn = useShellDraws('header')

  useEffect(() => {
    if (wsId) setActiveWorkspaceId(wsId)
  }, [wsId])

  if (!chatId) return null
  return (
    <WorkspaceStoreContext.Provider value={paneStore(wsId)}>
      <ChatHeaderSlotProvider>
        <div className="chat-pane-host relative flex h-full min-h-0 w-full flex-col overflow-hidden">
          <TabTitle chatId={chatId} client={client} />
          {!isHeaderDrawn && <PaneTop chatId={chatId} wsId={wsId} client={client} />}
          <div className="min-h-0 flex-1">
            <AgentChatPaneGate
              chatId={chatId}
              runnerId=""
              wsId={wsId ?? ''}
              paneId={ROOT_PANE_ID}
              isActivePane={active}
              isVisible={active || isHeaderDrawn || !isDraftChatId(chatId)}
              draftSurface={surface}
              onPlaceDraft={(folderId) => placeDraft(client, chatId, folderId)}
              onDismissDraft={() => client.runCommand(DISMISS_NEW_THREAD)}
              onDraftHeight={(height) => client.setHeight(height)}
            />
          </div>
        </div>
      </ChatHeaderSlotProvider>
    </WorkspaceStoreContext.Provider>
  )
}

function TabTitle({ chatId, client }: { chatId: string; client: Pick<PaneClient, 'setTitle'> }) {
  const named = useChatField(chatId, (c) => c?.title ?? '')
  const sent = useChatStore((s) => s.sending[chatId]?.find((item) => item.carried)?.text)
  const title = named || ((sent && withThreadNames(sent).trim().split('\n', 1)[0]?.trim()) ?? '')
  useEffect(() => {
    if (title) client.setTitle(title)
  }, [client, title])
  return null
}

interface PaneTopProps {
  chatId: string
  wsId: string | null
  client: HostClient
}

function PaneTop(props: PaneTopProps) {
  if (isDraftChatId(props.chatId)) return <WindowGrip controls={props.client} />
  return <HostHeader {...props} />
}

function HostHeader({ chatId, wsId, client }: PaneTopProps) {
  const chips = useThreadChips(client)
  const awaiting = useStore(chatSession, (s) => s.awaiting)
  return (
    <ChatPaneHeader
      chatId={chatId}
      wsId={wsId}
      chips={chips}
      onChip={awaiting ? undefined : (chip) => client.slotAction(chip.extensionId, chip.action)}
      onToggleIde={awaiting ? undefined : () => client.runCommand(TOGGLE_IDE)}
      controls={client}
    />
  )
}

function paneStore(wsId: string | null) {
  return wsId ? getOrCreateWorkspaceStore(wsId) : detachedWorkspaceStore()
}

function usePaneWorkspace(chatId: string | null): string | null {
  const paneWsId = useStore(windowPaneStore, (s) => s.panes[ROOT_PANE_ID]?.workspaceId ?? null)
  const listed = useChatField(chatId ?? '', (c) => c?.workspaceId || null)
  const own = chatId && !isDraftChatId(chatId) ? chatId : null
  return listed ?? paneWsId ?? own
}
