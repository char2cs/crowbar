import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

export function ensureBufferInPane(paneId: string, bufferId: string): string | null {
  const state = windowPaneStore.getState()
  const paneActions = state.paneActions
  const pane = paneActions.getPaneById(paneId)
  if (!pane) return null

  if (pane.editorTabIds.includes(bufferId)) {
    paneActions.activateEditorTabInPane(paneId, bufferId)
    return paneId
  }
  const tab = state.buffers.find((b) => b.id === bufferId)
  if (tab) paneActions.addEditorTabToPane(paneId, tab)
  return paneId
}
