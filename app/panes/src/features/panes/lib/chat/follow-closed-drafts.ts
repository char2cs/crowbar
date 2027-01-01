import {
  isDraftChatId,
  placesOfDraft,
  useDraftSendingStore,
} from '@/features/agent/lib/chat/draft-chat'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { ViewState } from '@/features/panes/types/view/view-state'

function shownDrafts(panes: ViewState['panes']): Set<string> {
  const shown = Object.values(panes).flatMap(({ chatId }) => chatId ?? [])
  return new Set(shown.filter((id) => isDraftChatId(id) && !placesOfDraft(id)))
}

async function forgetDrafts(draftIds: string[]): Promise<void> {
  const { forgetDraft } = await import('@/components/layout/draft/draft-thread')
  draftIds.forEach(forgetDraft)
}

export function followClosedDrafts(): () => void {
  return windowPaneStore.subscribe(({ panes }, { panes: before }) => {
    if (panes === before) return
    const shown = shownDrafts(panes)
    const sending = useDraftSendingStore.getState()
    const closed = [...shownDrafts(before)].filter((id) => !shown.has(id) && !sending[id])
    if (closed.length > 0) void forgetDrafts(closed)
  })
}
