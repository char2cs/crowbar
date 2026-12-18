import { nanoid } from 'nanoid'
import { fillPane, insertPane, movePane } from '@/features/panes/lib/view/view-ops'
import { getPaneSplitDropOptions } from '@/features/panes/lib/layout/pane-drop-zones'
import { focusPane, homeOf, makePane, projectOf } from '@/features/panes/lib/view/view-state'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import type { InsertAt } from '@/features/panes/types/drop/insert-at'
import type { PaneActions } from '@/features/panes/types/pane/pane-actions'
import type { PaneDropZone } from '@/features/panes/types/drop/pane-drop-zone'
import type { PaneSet } from '@/features/panes/types/pane/pane-set'
import type { ViewState } from '@/features/panes/types/view/view-state'

const CENTER = 'center'
const RIGHT = 'right'
const VIEW_KIND = 'view'
const SPLIT_KIND = 'split'

interface ChatDrop {
  chatId: string
  paneId: string
  zone: NonNullable<PaneDropZone>
  workspaceId: string | null
}

function fillEmptyPane(state: ViewState, drop: ChatDrop, existing: string | undefined): void {
  if (existing) {
    focusPane(state, existing)
    return
  }
  const { chatId, paneId, workspaceId } = drop
  const home = homeOf(state, paneId)
  const projectId =
    home?.kind === VIEW_KIND ? projectOf(state, home.viewId) : (state.activeProjectId ?? '')
  const seat = { chatId, runnerId: null, projectId, workspaceId }
  if (fillPane(state, paneId, seat) === undefined) return
  focusPane(state, paneId)
}

function dropBeside(state: ViewState, drop: ChatDrop, existing: string | undefined): void {
  const options = getPaneSplitDropOptions(drop.zone === CENTER ? RIGHT : drop.zone)
  if (!options) return
  const at: InsertAt = { kind: SPLIT_KIND, targetPaneId: drop.paneId, ...options }
  if (existing) {
    if (existing !== drop.paneId) movePane(state, existing, at)
    focusPane(state, existing)
    return
  }
  const id = nanoid()
  const pane = makePane(id, null, { chatId: drop.chatId, workspaceId: drop.workspaceId })
  if (insertPane(state, pane, at) !== undefined) focusPane(state, id)
}

function dropChatOnPane(state: ViewState, drop: ChatDrop): void {
  const target = state.panes[drop.paneId]
  if (!target) return
  const existing = chatPaneIndex(state.panes).get(drop.chatId)
  if (drop.zone === CENTER && target.chatId === null) {
    fillEmptyPane(state, drop, existing)
    return
  }
  dropBeside(state, drop, existing)
}

export function createChatDropActions(set: PaneSet): Pick<PaneActions, 'dropChatOnPane'> {
  return {
    dropChatOnPane: (chatId, paneId, zone, workspaceId = null) =>
      set((state) => dropChatOnPane(state, { chatId, paneId, zone, workspaceId })),
  }
}
