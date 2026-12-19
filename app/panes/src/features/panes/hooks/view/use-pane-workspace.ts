import { useSyncExternalStore } from 'react'
import { useWorkspaceStore } from '@/features/workspace/stores/registry/workspace-context'
import {
  getActiveWorkspaceId,
  getWorkspaceStore,
  subscribeActiveWorkspaceId,
<<<<<<< HEAD:app/panes/src/features/panes/hooks/view/use-pane-workspace.ts
} from '@/features/workspace/stores/registry/workspace-store-registry'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
=======
} from '@/features/workspace/stores/registry/workspace-store-registry'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/panes/hooks/use-pane-workspace.ts

export function usePaneWorkspace(pane: Pick<PaneGroup, 'chatId' | 'workspaceId'>) {
  const ambientStore = useWorkspaceStore()
  const chatWsId = usePaneChatWorkspaceId(pane)
  const followedWsId = useSyncExternalStore(subscribeActiveWorkspaceId, () =>
    pane.chatId ? null : getActiveWorkspaceId(),
  )
  const wsId = chatWsId ?? followedWsId ?? ambientStore.getState().workspaceId
  const chatStore =
    (chatWsId && getWorkspaceStore(chatWsId)) ||
    getWorkspaceStore(getActiveWorkspaceId() ?? '') ||
    ambientStore
  return { wsId, chatWsId, chatStore }
}

export function usePaneChatWorkspaceId(pane: Pick<PaneGroup, 'chatId' | 'workspaceId'> | null) {
  const runsIn = useChatField(pane?.chatId ?? '', (c) => c?.workspaceId || null)
  return pane?.chatId ? (runsIn ?? pane.workspaceId ?? null) : null
}
