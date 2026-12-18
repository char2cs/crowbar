import {
  hydrateWindowPaneLayout,
  placeRestoredPanesOnceSynced,
} from '@/features/window/lib/hydrate'
import { preloadAgentChatPane } from '@/features/panes/lib/chat/chat-surface-loader'
import { holdShownChatFeeds } from '@/features/panes/lib/chat/shown-chat-feeds'
import { showingLayout } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { markStart } from '@/lib/perf/instrumentation'
import {
  hydrateHostPlacements,
  startHostPlacementCache,
} from '@/features/hosts/lib/placement/host-placements'
import { retireOrphanedStorage } from '@/lib/persistence/retired-storage'
import { hostsRegistered } from '@/features/hosts/lib/pairing/host-registration'
import { hasPairedRemote, useHostConfigStore } from '@/features/hosts/stores/host-config-store'

export async function hydrateCriticalStores(): Promise<void> {
  void retireOrphanedStorage()
  const remoteHosts = prepareRemoteHosts()
  try {
    await Promise.all([hydrateWindowPaneLayout(), hydrateHostPlacements()])
    startHostPlacementCache()
  } catch (err) {
    if (remoteHosts) await remoteHosts
    throw err
  }
  const chatSurface = showsChat() ? preloadAgentChatPane() : undefined
  void holdShownChatFeeds()
  if (chatSurface) markStart('chat:first-row')
  if (remoteHosts) await remoteHosts
  placeRestoredPanesOnceSynced()
  try {
    await chatSurface
  } catch {
    return
  }
}

function prepareRemoteHosts(): Promise<void> | undefined {
  if (!hasPairedRemote(useHostConfigStore.getState())) return undefined
  return hostsRegistered()
}

function showsChat(): boolean {
  const state = windowPaneStore.getState()
  return getAllLeafIds(showingLayout(state)).some((id) => state.panes[id]?.chatId)
}
