import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { PaneParams } from '@/sdk/pane/pane-params'
import { paramsOf } from '../../document/draft-target'

export function announced(chatId: string): PaneParams {
  const { placement, draft } = windowPaneStore.getState().panes[ROOT_PANE_ID] ?? {}
  return { threadId: chatId, ...(placement && { placement }), ...(draft && paramsOf(draft)) }
}
