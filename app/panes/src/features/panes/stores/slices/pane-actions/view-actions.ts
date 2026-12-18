import { nanoid } from 'nanoid'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { releaseClosedChat } from '@/features/panes/lib/buffer/release-closed-chat'
import { paneChatWorkspaceId } from '@/features/panes/lib/chat/pane-chat-workspace-id'
import { pinView, settlePinnedOrder, unpinView } from '@/features/panes/lib/view/view-pins'
import {
  fillPane,
  insertPane,
  keepUnsavedTabs,
  movePane,
  removePane,
  removeView,
} from '@/features/panes/lib/view/view-ops'
import {
  focusPane,
  homeOf,
  makePane,
  mayShow,
  nextViewFor,
  projectOf,
  showView,
  touchPane,
  viewChatIds,
  viewMembers,
} from '@/features/panes/lib/view/view-state'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import type { InsertAt } from '@/features/panes/types/drop/insert-at'
import type { PaneActions } from '@/features/panes/types/pane/pane-actions'
import type { PaneGet } from '@/features/panes/types/pane/pane-get'
import type { PaneSet } from '@/features/panes/types/pane/pane-set'
import type { ViewMember } from '@/features/panes/types/view/view-member'
import type { ViewState } from '@/features/panes/types/view/view-state'

const VIEW_KIND = 'view'

type ViewActions = Pick<
  PaneActions,
  | 'openChat'
  | 'detachPane'
  | 'closePane'
  | 'closeView'
  | 'reorderView'
  | 'pinView'
  | 'unpinView'
  | 'activateView'
  | 'setActiveProject'
  | 'closeViewsForProject'
>

type OpenChatOptions = Parameters<PaneActions['openChat']>[1]

interface ChatRequest {
  chatId: string
  projectId: string
  runnerId: string | null
  workspaceId: string | null
  foreign: boolean
}

function isForeignProject(state: ViewState, projectId: string): boolean {
  const bothScoped = !!projectId && !!state.activeProjectId
  return bothScoped && projectId !== state.activeProjectId
}

function fillStageWithChat(state: ViewState, request: ChatRequest): boolean {
  const { chatId, projectId, runnerId, workspaceId } = request
  const leaves = getAllLeafIds(state.stage)
  const target = leaves.includes(state.activePaneId) ? state.activePaneId : leaves[0]
  const viewId = fillPane(state, target, { chatId, runnerId, projectId, workspaceId })
  if (!viewId) return false
  showView(state, viewId, target)
  return true
}

function insertChatView(state: ViewState, request: ChatRequest): void {
  const { chatId, projectId, runnerId, workspaceId } = request
  const paneId = nanoid()
  const pane = makePane(paneId, null, { chatId, runnerId, workspaceId })
  const viewId = insertPane(state, pane, { kind: VIEW_KIND, projectId })
  if (!viewId) return
  if (request.foreign) {
    state.activeViewByProject[projectId] = viewId
    touchPane(state, paneId)
    return
  }
  showView(state, viewId, paneId)
}

function openChat(state: ViewState, chatId: string, opts: OpenChatOptions = {}): void {
  const existing = chatPaneIndex(state.panes).get(chatId)
  if (existing) {
    focusPane(state, existing)
    return
  }
  const projectId = opts.projectId || state.activeProjectId || ''
  const request: ChatRequest = {
    chatId,
    projectId,
    runnerId: opts.runnerId ?? null,
    workspaceId: opts.workspaceId ?? null,
    foreign: isForeignProject(state, projectId),
  }
  const stageIsShowing = !request.foreign && state.activeViewId === null
  if (stageIsShowing && fillStageWithChat(state, request)) return
  insertChatView(state, request)
}

function detachPane(state: ViewState, paneId: string): void {
  const home = homeOf(state, paneId)
  if (!state.panes[paneId]?.chatId || home?.kind !== VIEW_KIND) return
  if (viewChatIds(state, home.viewId).length < 2) return
  const source = state.views[home.viewId]
  const wasShowing = state.activeViewId === source.id
  const target: InsertAt = { kind: VIEW_KIND, projectId: source.projectId, after: source.id }
  const moved = movePane(state, paneId, target)
  const viewId = state.panes[paneId]?.viewId
  const shouldFollow = moved && wasShowing
  if (shouldFollow && viewId) showView(state, viewId, paneId)
}

function releaseMembers(get: PaneGet, members: readonly ViewMember[]): void {
  for (const { chatId, workspaceId } of members) {
    releaseClosedChat(chatId, workspaceId, () => get().panes)
  }
}

function closePane(set: PaneSet, get: PaneGet, paneId: string): void {
  const pane = get().panes[paneId]
  set((state) => {
    keepUnsavedTabs(state, paneId)
    removePane(state, paneId)
  })
  if (!pane?.chatId) return
  releaseMembers(get, [{ chatId: pane.chatId, workspaceId: paneChatWorkspaceId(pane) }])
}

function closeView(set: PaneSet, get: PaneGet, viewId: string): void {
  const members = viewMembers(get(), viewId)
  set((state) => removeView(state, viewId))
  releaseMembers(get, members)
}

function reorderView(
  state: ViewState,
  viewId: string,
  targetId: string,
  mode: 'before' | 'after',
): void {
  const unknown = !state.views[viewId] || !state.views[targetId]
  if (viewId === targetId || unknown) return
  const order = state.viewOrder.filter((id) => id !== viewId)
  order.splice(order.indexOf(targetId) + (mode === 'after' ? 1 : 0), 0, viewId)
  state.viewOrder = order
  settlePinnedOrder(state)
}

function activateView(state: ViewState, viewId: string): void {
  if (!state.views[viewId] || viewId === state.activeViewId) return
  if (mayShow(state, viewId)) {
    showView(state, viewId)
    return
  }
  state.activeViewByProject[projectOf(state, viewId)] = viewId
}

function adoptUnownedViews(state: ViewState, projectId: string): boolean {
  for (const view of Object.values(state.views)) {
    if (!view.projectId) view.projectId = projectId
  }
  if (!state.activeViewId || projectOf(state, state.activeViewId) !== projectId) return false
  state.activeViewByProject[projectId] = state.activeViewId
  return true
}

function setActiveProject(state: ViewState, projectId: string): void {
  if (state.activeProjectId === projectId) return
  const first = state.activeProjectId === null
  state.activeProjectId = projectId
  if (first && adoptUnownedViews(state, projectId)) return
  const remembered = state.activeViewByProject[projectId]
  if (remembered && state.views[remembered]?.projectId === projectId) {
    showView(state, remembered)
    return
  }
  if (state.activeViewId && projectOf(state, state.activeViewId) === projectId) return
  showView(state, nextViewFor(state, projectId))
}

function closeViewsForProject(set: PaneSet, get: PaneGet, projectId: string): void {
  const doomed = get().viewOrder.filter((id) => get().views[id]?.projectId === projectId)
  for (const viewId of doomed) get().paneActions.closeView(viewId)
  set((state) => {
    delete state.activeViewByProject[projectId]
  })
}

export function createViewActions(set: PaneSet, get: PaneGet): ViewActions {
  return {
    openChat: (chatId, opts) => set((state) => openChat(state, chatId, opts)),
    detachPane: (paneId) => set((state) => detachPane(state, paneId)),
    closePane: (paneId) => closePane(set, get, paneId),
    closeView: (viewId) => closeView(set, get, viewId),
    reorderView: (viewId, targetId, mode) =>
      set((state) => reorderView(state, viewId, targetId, mode)),
    pinView: (viewId) => set((state) => pinView(state, viewId)),
    unpinView: (viewId) => set((state) => unpinView(state, viewId)),
    activateView: (viewId) => set((state) => activateView(state, viewId)),
    setActiveProject: (projectId) => set((state) => setActiveProject(state, projectId)),
    closeViewsForProject: (projectId) => closeViewsForProject(set, get, projectId),
  }
}
