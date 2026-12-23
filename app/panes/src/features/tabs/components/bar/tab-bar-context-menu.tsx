import { revealInFolder } from '@/features/file-explorer/file-tree-handlers'
import { reloadBufferFromDisk } from '@/features/editor/lib/buffer/reload-buffer'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { useBufferActions } from '@/features/workspace/stores/hooks/use-buffer-store'
import { usePaneActions } from '@/features/workspace/stores/hooks/use-pane-store'
import { useWorkspaceIsLocal } from '@/lib/host/host-resolve'
import { getRelativePath } from '@/lib/file/file-paths'
import TabContextMenu from './tab-context-menu'
import type { TabMenuState } from '@/features/tabs/types/tab-menu-state'

const writeText = (text: string) => navigator.clipboard.writeText(text)

function paneBuffersInOrder(paneId: string | undefined): PaneContent[] {
  if (!paneId) return []
  const state = windowPaneStore.getState()
  const byId = new Map(state.buffers.map((b) => [b.id, b]))
  return (state.panes[paneId]?.editorTabIds ?? []).flatMap((id) => byId.get(id) ?? [])
}

interface CloseActions {
  removeEditorTabFromPane: (paneId: string, bufferId: string) => void
  closeBuffer: (bufferId: string) => void
}

function closeUnpinned(buffers: PaneContent[], paneId: string | undefined, actions: CloseActions) {
  for (const b of buffers) {
    if (b.isPinned || b.isUncloseable) continue
    if (paneId) actions.removeEditorTabFromPane(paneId, b.id)
    actions.closeBuffer(b.id)
  }
}

function buffersAfter(paneId: string | undefined, bufferId: string): PaneContent[] {
  const buffers = paneBuffersInOrder(paneId)
  const idx = buffers.findIndex((b) => b.id === bufferId)
  return idx === -1 ? [] : buffers.slice(idx + 1)
}

function confirmReload(buffer: PaneContent) {
  return window.confirm(`Discard unsaved changes to ${buffer.name} and reload it from disk?`)
}

export function TabBarContextMenu({
  menu,
  paneId,
  wsId,
  onClose,
  onPin,
  onCloseTab,
}: {
  menu: TabMenuState
  paneId?: string
  wsId?: string | null
  onClose: () => void
  onPin: (bufferId: string) => void
  onCloseTab: (bufferId: string) => void
}) {
  const { removeEditorTabFromPane } = usePaneActions()
  const { closeBuffer } = useBufferActions()
  const actions = { removeEditorTabFromPane, closeBuffer }
  const menuWorkspaceId = menu.buffer?.workspaceId
  const menuOnLocalHost = useWorkspaceIsLocal(menuWorkspaceId ?? '')
  const closeOthers = (keep: string) =>
    closeUnpinned(
      paneBuffersInOrder(paneId).filter((b) => b.id !== keep),
      paneId,
      actions,
    )

  return (
    <TabContextMenu
      isOpen={menu.isOpen}
      position={menu.position}
      buffer={menu.buffer}
      onClose={onClose}
      onPin={onPin}
      onCloseTab={onCloseTab}
      onCloseOthers={closeOthers}
      onCloseAll={() => closeUnpinned(paneBuffersInOrder(paneId), paneId, actions)}
      onCloseToRight={(id) => closeUnpinned(buffersAfter(paneId, id), paneId, actions)}
      onCopyPath={(path) => void writeText(path)}
      onCopyRelativePath={(path) => void writeText(wsId ? getRelativePath(path, wsId) : path)}
      onReload={(bufferId) => void reloadBufferFromDisk(bufferId, confirmReload)}
      onRevealInFinder={
        menuWorkspaceId && menuOnLocalHost
          ? (path) => revealInFolder(menuWorkspaceId, path)
          : undefined
      }
    />
  )
}
