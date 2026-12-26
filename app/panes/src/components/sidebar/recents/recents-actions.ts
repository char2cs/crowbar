import type { useNavigate } from '@tanstack/react-router'
import { openChatRoute } from '@/components/layout/action/open-actions'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'

type NavigateFn = ReturnType<typeof useNavigate>

export function focusRecent(viewId: string, navigate: NavigateFn): void {
  const { views, panes, mostRecentActivePaneIds, paneActions } = windowPaneStore.getState()
  const view = views[viewId]
  if (!view) return
  const members = getAllLeafIds(view.layout).filter((id) => panes[id]?.chatId)
  const memberSet = new Set(members)
  const paneId = mostRecentActivePaneIds.find((id) => memberSet.has(id)) ?? members[0]
  const pane = paneId ? panes[paneId] : undefined
  if (!paneId || !pane?.chatId) return
  paneActions.setActivePane(paneId)
  openChatRoute(pane.chatId, navigate)
}

export function closeRecent(viewId: string): void {
  windowPaneStore.getState().paneActions.closeView(viewId)
}

export function closeRecentChat(chatId: string): void {
  const paneId = chatPaneIndex(windowPaneStore.getState().panes).get(chatId)
  if (paneId) windowPaneStore.getState().paneActions.closePane(paneId)
}
