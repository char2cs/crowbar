import { useMemo, useSyncExternalStore } from 'react'
import { entityStore } from '@/core/entities/entity/entity-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { paneChatWorkspaceId } from '@/features/panes/lib/chat/pane-chat-workspace-id'

const ID_DELIM = '\x00'

function subscribePanesAndChats(onChange: () => void): () => void {
  const panes = windowPaneStore.subscribe(onChange)
  const chats = entityStore.subscribe(onChange)
  return () => {
    panes()
    chats()
  }
}

function activePaneWorkspaceId(): string | null {
  const { panes, activePaneId } = windowPaneStore.getState()
  return paneChatWorkspaceId(panes[activePaneId])
}

export function useActivePaneWorkspaceId(): string | null {
  return useSyncExternalStore(subscribePanesAndChats, activePaneWorkspaceId, activePaneWorkspaceId)
}

function workspaceIdsKey(ids: Iterable<string | null | undefined>): string {
  return [...new Set([...ids].filter(Boolean))].sort().join(ID_DELIM)
}

function viewWorkspaceIdsKey(): string {
  const panes = Object.values(windowPaneStore.getState().panes)
  return workspaceIdsKey(panes.map((pane) => (pane.viewId ? paneChatWorkspaceId(pane) : null)))
}

function subscribePanes(onChange: () => void): () => void {
  return windowPaneStore.subscribe(onChange)
}

function editorWorkspaceIdsKey(): string {
  const { panes, buffers } = windowPaneStore.getState()
  const bufferWorkspace = new Map(buffers.map((b) => [b.id, b.workspaceId]))
  const tabIds = Object.values(panes).flatMap((pane) => pane.editorTabIds)
  return workspaceIdsKey(tabIds.map((tabId) => bufferWorkspace.get(tabId)))
}

export function usePaneEditorWorkspaceIds(): string[] {
  const key = useSyncExternalStore(subscribePanes, editorWorkspaceIdsKey, editorWorkspaceIdsKey)
  return useMemo(() => (key ? key.split(ID_DELIM) : []), [key])
}

export function useViewWorkspaceIds(): string[] {
  const key = useSyncExternalStore(subscribePanesAndChats, viewWorkspaceIdsKey, viewWorkspaceIdsKey)
  return useMemo(() => (key ? key.split(ID_DELIM) : []), [key])
}
