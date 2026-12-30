import {
  hydrateWindowPaneLayout,
  placeRestoredPanesOnceSynced,
} from '@/features/window/lib/hydrate'
import { preloadAgentChatPane } from '@/features/panes/lib/chat/chat-surface-loader'
import { holdShownChatFeeds } from '@/features/panes/lib/chat/shown-chat-feeds'
import { showingLayout } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { reportBackground } from '@/lib/errors/report'
import { hydrateSidebarUi } from '@/features/window/stores/sidebar-ui-store'
import { markStart } from '@/lib/perf/instrumentation'
import {
  hydrateHostPlacements,
  startHostPlacementCache,
} from '@/features/hosts/lib/placement/host-placements'
import { retireOrphanedStorage } from '@/lib/persistence/retired-storage'

export async function hydrateCriticalStores(): Promise<void> {
  void retireOrphanedStorage()
  const sidebar = hydrateSidebarUi().catch((err: unknown) =>
    reportBackground(err, { action: 'Restore the sidebar' }),
  )
  await Promise.all([hydrateWindowPaneLayout(), hydrateHostPlacements(), sidebar])
  startHostPlacementCache()
  const chatSurface = showsChat() ? preloadAgentChatPane() : undefined
  void holdShownChatFeeds()
  if (chatSurface) markStart('chat:first-row')
  placeRestoredPanesOnceSynced()
  try {
    await chatSurface
  } catch {
    return
  }
}

function showsChat(): boolean {
  const state = windowPaneStore.getState()
  return getAllLeafIds(showingLayout(state)).some((id) => state.panes[id]?.chatId)
}
