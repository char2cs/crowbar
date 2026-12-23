import type { attachFeed } from '@/features/agent/stores/feed/chat-feed'
import { showingLayout } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { subscribeHostResolution } from '@/lib/host/host-resolve'
import { feedHostOf } from '@/features/hosts/lib/placement/host-resolve-cached'

export function shownChats(): string[] {
  const state = windowPaneStore.getState()
  return getAllLeafIds(showingLayout(state)).flatMap((paneId) => state.panes[paneId]?.chatId || [])
}

class ShownChatFeeds {
  private readonly held = new Map<string, () => void>()
  private started: Promise<void> | null = null

  readonly hold = (): Promise<void> => {
    this.started ??= import('@/features/agent/stores/feed/chat-feed').then(({ attachFeed }) =>
      this.follow(attachFeed),
    )
    return this.started
  }

  private follow(attach: typeof attachFeed): void {
    const sync = () => this.sync(attach)
    sync()
    windowPaneStore.subscribe(sync)
    subscribeHostResolution(sync)
  }

  private sync(attach: typeof attachFeed): void {
    const shown = shownFeeds()
    this.releaseHidden(shown)
    for (const [key, [hostId, chatId]] of shown) {
      if (!this.held.has(key)) this.held.set(key, attach(hostId, chatId))
    }
  }

  private releaseHidden(shown: ReadonlyMap<string, unknown>): void {
    for (const [key, release] of this.held) {
      if (shown.has(key)) continue
      release()
      this.held.delete(key)
    }
  }
}

function shownFeeds(): Map<string, [hostId: string, chatId: string]> {
  const shown = new Map<string, [hostId: string, chatId: string]>()
  for (const chatId of shownChats()) {
    const hostId = feedHostOf(chatId)
    if (hostId) shown.set(`${hostId}\n${chatId}`, [hostId, chatId])
  }
  return shown
}

function createShownChatFeeds(): ShownChatFeeds {
  return new ShownChatFeeds()
}

export const { hold: holdShownChatFeeds } = createShownChatFeeds()
