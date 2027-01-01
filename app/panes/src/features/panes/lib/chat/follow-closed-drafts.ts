import { forgetDraftAttempt } from '@/features/agent/composer/draft/persist/draft-attempt'
import { forgetDraftFiles } from '@/features/agent/composer/draft/persist/draft-file'
import { writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { forgetDraftPick } from '@/features/agent/composer/draft/persist/draft-pick'
import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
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

function forgetDraft(draftId: string): void {
  writeDraft(draftId, '')
  forgetDraftPick(draftId)
  forgetFooterValues(draftId)
  forgetDraftAttempt(draftId)
  void forgetDraftFiles(draftId)
}

export function followClosedDrafts(): () => void {
  return windowPaneStore.subscribe(({ panes }, { panes: before }) => {
    if (panes === before) return
    const shown = shownDrafts(panes)
    const sending = useDraftSendingStore.getState()
    const closed = [...shownDrafts(before)].filter((id) => !shown.has(id) && !sending[id])
    closed.forEach(forgetDraft)
  })
}
