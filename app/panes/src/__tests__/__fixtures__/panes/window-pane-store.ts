import { windowPaneStore, type WindowPaneStore } from '@/features/panes/stores/window-pane-store'
import { documentRefOf, documentUri } from '@/features/editor/documents/registry/document-ref'
import { getEditorHost } from '@/features/editor/host/editor-host'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

export function resetWindowPaneStoreForTests(target: WindowPaneStore = windowPaneStore): void {
  for (const b of target.getState().buffers) {
    if (isEditorContent(b) && b.path)
      getEditorHost()?.documents.release(documentUri(documentRefOf(b)))
  }
  const fresh = target.getInitialState()
  target.setState({
    panes: fresh.panes,
    views: fresh.views,
    viewOrder: fresh.viewOrder,
    stage: fresh.stage,
    bottomLayout: fresh.bottomLayout,
    activeViewId: fresh.activeViewId,
    activePaneId: fresh.activePaneId,
    fullscreenPaneId: fresh.fullscreenPaneId,
    mostRecentActivePaneIds: fresh.mostRecentActivePaneIds,
    activeViewByProject: fresh.activeViewByProject,
    activeProjectId: fresh.activeProjectId,
    buffers: fresh.buffers,
    closedBuffersHistory: fresh.closedBuffersHistory,
    pendingClose: fresh.pendingClose,
    maxOpenTabs: fresh.maxOpenTabs,
  })
}

export function freshWindowPaneStore(): WindowPaneStore {
  resetWindowPaneStoreForTests()
  return windowPaneStore
}

const withActiveBuffer = (content: EditorContent, paneId: string) => (state: WindowPaneState) => ({
  buffers: [content],
  panes: {
    ...state.panes,
    [paneId]: { ...state.panes[paneId]!, activeEditorTabId: content.id },
  },
})

export function activateEditorBuffer(content: EditorContent, paneId: string): void {
  windowPaneStore.setState(withActiveBuffer(content, paneId))
}
