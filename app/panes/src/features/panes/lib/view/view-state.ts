import { nanoid } from 'nanoid'
import { BOTTOM_PANE_ID, ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import type { LayoutNode } from '@/features/panes/types/layout/layout-node'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import type { PaneHome } from '@/features/panes/types/pane/pane-home'
import type { ViewMember } from '@/features/panes/types/view/view-member'
import type { ViewState } from '@/features/panes/types/view/view-state'
import { createLeaf, findLeaf, getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { paneChatWorkspaceId } from '@/features/panes/lib/chat/pane-chat-workspace-id'

const VIEW_HOME = 'view'
const STAGE_HOME = 'stage'
const BOTTOM_HOME = 'bottom'

type Panes = Pick<ViewState, 'panes'>
type Views = Pick<ViewState, 'views'>
type Stage = Pick<ViewState, 'stage'>
type BottomLayout = Pick<ViewState, 'bottomLayout'>

export function makePane(
  id: string,
  viewId: string | null,
  init: Partial<Omit<PaneGroup, 'id' | 'viewId' | 'type'>> = {},
): PaneGroup {
  return {
    id,
    type: 'group',
    chatId: null,
    runnerId: null,
    workspaceId: null,
    editorTabIds: [],
    activeEditorTabId: null,
    editorOpen: false,
    chatSelected: true,
    ...init,
    viewId,
  }
}

export function initialViewState(): Omit<ViewState, 'activeProjectId'> {
  const panes = {
    [ROOT_PANE_ID]: makePane(ROOT_PANE_ID, null),
    [BOTTOM_PANE_ID]: makePane(BOTTOM_PANE_ID, null),
  }
  return {
    panes,
    views: {},
    viewOrder: [],
    activeViewId: null,
    activeViewByProject: {},
    stage: createLeaf(ROOT_PANE_ID),
    bottomLayout: createLeaf(BOTTOM_PANE_ID),
    activePaneId: ROOT_PANE_ID,
    mostRecentActivePaneIds: [ROOT_PANE_ID],
    fullscreenPaneId: null,
  }
}

export function showingLayout(state: Views & Stage & Pick<ViewState, 'activeViewId'>): LayoutNode {
  const view = state.activeViewId ? state.views[state.activeViewId] : undefined
  return view ? view.layout : state.stage
}

export function homeOf(
  state: Panes & Views & Stage & BottomLayout,
  paneId: string,
): PaneHome | null {
  const pane = state.panes[paneId]
  if (!pane) return null
  if (pane.viewId) return state.views[pane.viewId] ? { kind: VIEW_HOME, viewId: pane.viewId } : null
  if (findLeaf(state.bottomLayout, paneId)) return { kind: BOTTOM_HOME }
  if (findLeaf(state.stage, paneId)) return { kind: STAGE_HOME }
  return null
}

export function layoutOf(state: Views & Stage & BottomLayout, home: PaneHome): LayoutNode {
  if (home.kind === VIEW_HOME) return state.views[home.viewId].layout
  return home.kind === STAGE_HOME ? state.stage : state.bottomLayout
}

export function writeLayout(state: ViewState, home: PaneHome, layout: LayoutNode): void {
  if (home.kind === VIEW_HOME) {
    state.views[home.viewId].layout = layout
    return
  }
  if (home.kind === STAGE_HOME) {
    state.stage = layout
    return
  }
  state.bottomLayout = layout
}

export function viewChatIds(state: Panes & Views, viewId: string): string[] {
  const view = state.views[viewId]
  if (!view) return []
  return getAllLeafIds(view.layout).flatMap((id) => {
    const chatId = state.panes[id]?.chatId
    return chatId ? [chatId] : []
  })
}

export function viewMembers(state: Panes & Views, viewId: string): ViewMember[] {
  const view = state.views[viewId]
  if (!view) return []
  return getAllLeafIds(view.layout).flatMap((id) => {
    const pane = state.panes[id]
    return pane?.chatId ? [{ chatId: pane.chatId, workspaceId: paneChatWorkspaceId(pane) }] : []
  })
}

export function chatWorkspaceIn(
  panes: Readonly<Record<string, PaneGroup>>,
  chatId: string,
): string | null {
  for (const pane of Object.values(panes)) {
    if (pane.chatId === chatId) return paneChatWorkspaceId(pane)
  }
  return null
}

export function viewHasChat(state: ViewState, viewId: string): boolean {
  return viewChatIds(state, viewId).length > 0
}

export function touchPane(state: ViewState, paneId: string): void {
  state.mostRecentActivePaneIds = [
    paneId,
    ...state.mostRecentActivePaneIds.filter((id) => id !== paneId),
  ]
}

export function forgetPaneId(state: ViewState, paneId: string): void {
  state.mostRecentActivePaneIds = state.mostRecentActivePaneIds.filter((id) => id !== paneId)
  if (state.fullscreenPaneId === paneId) state.fullscreenPaneId = null
}

export function showView(state: ViewState, viewId: string | null, focusPaneId?: string): void {
  state.activeViewId = viewId && state.views[viewId] ? viewId : null
  const leaves = getAllLeafIds(showingLayout(state))
  const leafSet = new Set(leaves)
  const focus =
    focusPaneId && leafSet.has(focusPaneId)
      ? focusPaneId
      : (state.mostRecentActivePaneIds.find((id) => leafSet.has(id)) ?? leaves[0])
  state.activePaneId = focus
  touchPane(state, focus)
  const projectId = state.activeViewId ? state.views[state.activeViewId].projectId : ''
  if (state.activeViewId && projectId) state.activeViewByProject[projectId] = state.activeViewId
}

export function nextViewFor(
  state: ViewState,
  projectId: string | null,
  workspaces?: ReadonlySet<string | null>,
): string | null {
  const shows = (viewId: string) =>
    !workspaces?.size || viewMembers(state, viewId).some((m) => workspaces.has(m.workspaceId))
  const inProject = (viewId: string) =>
    projectId === null || state.views[viewId].projectId === projectId
  const eligible = (viewId: string | null | undefined): viewId is string => {
    if (!viewId || !state.views[viewId]) return false
    return inProject(viewId) && shows(viewId)
  }
  for (const paneId of state.mostRecentActivePaneIds) {
    const viewId = state.panes[paneId]?.viewId
    if (eligible(viewId)) return viewId
  }
  return state.viewOrder.find(eligible) ?? null
}

export function settleFocus(state: ViewState): void {
  const showing = getAllLeafIds(showingLayout(state))
  const bottom = getAllLeafIds(state.bottomLayout)
  if (showing.includes(state.activePaneId) || bottom.includes(state.activePaneId)) return
  const showingSet = new Set(showing)
  state.activePaneId = state.mostRecentActivePaneIds.find((id) => showingSet.has(id)) ?? showing[0]
}

function freshPaneId(state: ViewState): string {
  return state.panes[ROOT_PANE_ID] || state.views[ROOT_PANE_ID] ? nanoid() : ROOT_PANE_ID
}

export function resetStage(state: ViewState): void {
  const id = freshPaneId(state)
  state.panes[id] = makePane(id, null)
  state.stage = createLeaf(id)
}

export function projectOf(state: ViewState, viewId: string | null | undefined): string {
  return (viewId && state.views[viewId]?.projectId) || ''
}

export function mayShow(state: ViewState, viewId: string): boolean {
  const project = projectOf(state, viewId)
  return !project || !state.activeProjectId || project === state.activeProjectId
}

function focusViewPane(state: ViewState, viewId: string, paneId: string): void {
  if (mayShow(state, viewId)) {
    showView(state, viewId, paneId)
    return
  }
  state.activeViewByProject[projectOf(state, viewId)] = viewId
  touchPane(state, paneId)
}

export function focusPane(state: ViewState, paneId: string): void {
  const home = homeOf(state, paneId)
  if (!home) return
  if (home.kind === VIEW_HOME) {
    focusViewPane(state, home.viewId, paneId)
    return
  }
  if (home.kind === STAGE_HOME && state.activeViewId !== null) {
    showView(state, null, paneId)
    return
  }
  state.activePaneId = paneId
  touchPane(state, paneId)
}

export function resetBottom(state: ViewState): void {
  state.panes[BOTTOM_PANE_ID] = makePane(BOTTOM_PANE_ID, null)
  state.bottomLayout = createLeaf(BOTTOM_PANE_ID)
}
