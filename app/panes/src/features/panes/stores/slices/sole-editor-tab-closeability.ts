import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { homeOf, layoutOf } from '@/features/panes/lib/view/view-state'
import type { WindowPaneState } from '../window-pane-state'

export function paneCanSafelyLoseLastTab(state: WindowPaneState, paneId: string): boolean {
  if (state.panes[paneId]?.chatId) return true
  const home = homeOf(state, paneId)
  return !!home && getAllLeafIds(layoutOf(state, home)).length > 1
}

export function syncSoleEditorTabCloseability(state: WindowPaneState, paneId: string): void {
  const pane = state.panes?.[paneId]
  if (!pane || !Array.isArray(state.buffers)) return
  const sole = pane.editorTabIds.length === 1 && !paneCanSafelyLoseLastTab(state, paneId)
  const byId = new Map(state.buffers.map((b) => [b.id, b]))
  for (const id of pane.editorTabIds) {
    const buf = byId.get(id)
    if (buf) buf.isUncloseable = sole
  }
}
