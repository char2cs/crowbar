import { nanoid } from 'nanoid'
import type { DraftTarget } from '@/entries/document/draft-target'
import { insertPane, keepUnsavedTabs, removePane } from '@/features/panes/lib/view/view-ops'
import { makePane } from '@/features/panes/lib/view/view-state'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import type { ChatPlacement } from '@/features/panes/types/chat-placement'
import type { PaneActions } from '@/features/panes/types/pane/pane-actions'
import type { PaneSet } from '@/features/panes/types/pane/pane-set'
import type { ViewState } from '@/features/panes/types/view/view-state'
import type { WindowPaneState } from '../../window-pane-state'

type RunnerActions = Pick<
  PaneActions,
  | 'setPaneRunner'
  | 'holdDraftTarget'
  | 'retargetPane'
  | 'forgetChat'
  | 'placeRestoredMembers'
  | 'adoptBackgroundChat'
>

interface Retarget {
  chatId: string
  runnerId: string | null
  placement?: ChatPlacement
}

function setPaneRunner(state: ViewState, paneId: string, runnerId: string | null): void {
  const pane = state.panes[paneId]
  if (pane && pane.runnerId !== runnerId) pane.runnerId = runnerId
}

function holdDraftTarget(state: ViewState, chatId: string, target: DraftTarget): void {
  const paneId = chatPaneIndex(state.panes).get(chatId)
  if (paneId) state.panes[paneId].draft = target
}

function retargetPane(
  state: ViewState,
  paneId: string,
  { chatId, runnerId, placement }: Retarget,
): void {
  if (!state.panes[paneId]?.chatId) return
  for (const other of Object.values(state.panes)) {
    if (other.id !== paneId && other.chatId === chatId) removePane(state, other.id)
  }
  const taker = state.panes[paneId]
  if (!taker) return
  taker.chatId = chatId
  delete taker.draft
  taker.runnerId = runnerId
  taker.placement = placement
}

function forgetChat(state: ViewState, chatId: string): void {
  const paneId = chatPaneIndex(state.panes).get(chatId)
  if (paneId) removePane(state, paneId)
}

function dropGonePane(state: WindowPaneState, chatId: string): void {
  const paneId = chatPaneIndex(state.panes).get(chatId)
  if (!paneId || state.panes[paneId].workspaceId) return
  keepUnsavedTabs(state, paneId)
  removePane(state, paneId)
}

function placeRestoredMembers(
  state: WindowPaneState,
  placed: ReadonlyMap<string, string>,
  gone: ReadonlySet<string>,
): void {
  for (const pane of Object.values(state.panes)) {
    const workspaceId = pane.chatId && !pane.workspaceId && placed.get(pane.chatId)
    if (workspaceId) pane.workspaceId = workspaceId
  }
  for (const chatId of gone) dropGonePane(state, chatId)
}

function adoptBackgroundChat(
  state: ViewState,
  chatId: string,
  projectId: string,
  workspaceId: string | null,
): void {
  if (chatPaneIndex(state.panes).has(chatId)) return
  insertPane(state, makePane(nanoid(), null, { chatId, workspaceId }), {
    kind: 'view',
    projectId,
  })
}

export function createRunnerActions(set: PaneSet): RunnerActions {
  return {
    setPaneRunner: (paneId, runnerId) => set((state) => setPaneRunner(state, paneId, runnerId)),
    holdDraftTarget: (chatId, target) => set((state) => holdDraftTarget(state, chatId, target)),
    retargetPane: (paneId, chatId, runnerId, placement) =>
      set((state) => retargetPane(state, paneId, { chatId, runnerId, placement })),
    forgetChat: (chatId) => set((state) => forgetChat(state, chatId)),
    placeRestoredMembers: (placed, gone) =>
      set((state) => placeRestoredMembers(state, placed, gone)),
    adoptBackgroundChat: (chatId, projectId, workspaceId = null) =>
      set((state) => adoptBackgroundChat(state, chatId, projectId, workspaceId)),
  }
}
