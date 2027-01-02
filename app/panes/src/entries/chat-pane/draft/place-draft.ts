import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { announced } from './announced'

export function placeDraft(
  client: Pick<PaneClient, 'setParams'>,
  chatId: string,
  folderId: string,
): void {
  const { panes, paneActions } = windowPaneStore.getState()
  const draft = panes[ROOT_PANE_ID]?.draft
  if (!draft || draft.folderId === folderId) return
  forgetFooterValues(chatId)
  paneActions.holdDraftTarget(chatId, { ...draft, folderId })
  client.setParams(announced(chatId))
}
