<<<<<<< HEAD:app/panes/src/features/panes/lib/chat/shown-chat-feeds.ts
import type { attachFeed } from '@/features/agent/stores/feed/chat-feed'
import { showingLayout } from '@/features/panes/lib/view/view-state'
=======
import type { attachFeed } from '@/features/agent/stores/feed/chat-feed'
import { showingLayout } from '@/features/panes/lib/view/view-state'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/panes/lib/shown-chat-feeds.ts
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { subscribeHostResolution } from '@/lib/host/host-resolve'
import { feedHostOf } from '@/features/hosts/lib/placement/host-resolve-cached'

const held = new Map<string, () => void>()
const holding = { started: null as Promise<void> | null }

export function shownChats(): string[] {
  const state = windowPaneStore.getState()
  return getAllLeafIds(showingLayout(state)).flatMap((paneId) => state.panes[paneId]?.chatId || [])
}

function holdShown(attach: typeof attachFeed) {
  const shown = new Map<string, [hostId: string, chatId: string]>()
  for (const chatId of shownChats()) {
    const hostId = feedHostOf(chatId)
    if (hostId) shown.set(`${hostId}\n${chatId}`, [hostId, chatId])
  }
  for (const [key, release] of held) {
    if (shown.has(key)) continue
    release()
    held.delete(key)
  }
  for (const [key, [hostId, chatId]] of shown) {
    if (!held.has(key)) held.set(key, attach(hostId, chatId))
  }
}

export function holdShownChatFeeds(): Promise<void> {
  holding.started ??= import('@/features/agent/stores/feed/chat-feed').then(({ attachFeed }) => {
    const hold = () => holdShown(attachFeed)
    hold()
    windowPaneStore.subscribe(hold)
    subscribeHostResolution(undefined, hold)
  })
  return holding.started
}
