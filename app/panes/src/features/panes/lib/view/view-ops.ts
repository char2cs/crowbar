import { nanoid } from 'nanoid'
import type { InsertAt } from '@/features/panes/types/drop/insert-at'
import type { LayoutNode } from '@/features/panes/types/layout/layout-node'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import type { PaneHome } from '@/features/panes/types/pane/pane-home'
import type { ViewState } from '@/features/panes/types/view/view-state'
import { hasUnsavedEdits, type PaneContent } from '@/features/panes/types/content/pane-content'
import {
  closeLayout,
  createLeaf,
  getAllLeafIds,
  getFirstLeafId,
  normalizeLayout,
  splitLayout,
} from '@/features/panes/lib/layout/pane-layout'
import { settlePinnedOrder } from './view-pins'
import { paneChatWorkspaceId } from '../chat/pane-chat-workspace-id'
import {
  forgetPaneId,
  homeOf,
  layoutOf,
  nextViewFor,
  resetBottom,
  resetStage,
  settleFocus,
  showView,
  viewHasChat,
  viewMembers,
  writeLayout,
} from './view-state'

const VIEW = 'view'
const STAGE = 'stage'
const BOTTOM = 'bottom'

type ViewInsert = Extract<InsertAt, { kind: 'view' }>
type SplitInsert = Extract<InsertAt, { kind: 'split' }>

interface ChatSeat {
  chatId: string
  runnerId: string | null
  projectId: string
  workspaceId?: string | null
}

export function commitViewWrite<S extends ViewState>(state: S, recipe: (state: S) => void): void {
  recipe(state)
  settleFocus(state)
}

export function removeView(state: ViewState, viewId: string): void {
  const view = state.views[viewId]
  if (!view) return
  const shown = new Set(viewMembers(state, viewId).map((m) => m.workspaceId))
  for (const id of getAllLeafIds(view.layout)) {
    delete state.panes[id]
    forgetPaneId(state, id)
  }
  dropRecord(state, viewId, shown)
}

function dropRecord(state: ViewState, viewId: string, shown: ReadonlySet<string | null>): void {
  const view = state.views[viewId]
  if (!view) return
  delete state.views[viewId]
  state.viewOrder = state.viewOrder.filter((id) => id !== viewId)
  for (const [projectId, id] of Object.entries(state.activeViewByProject)) {
    if (id === viewId) delete state.activeViewByProject[projectId]
  }
  if (state.activeViewId === viewId) {
    showView(state, nextViewFor(state, state.activeProjectId ?? view.projectId, shown))
  }
}

function promoteStage(state: ViewState, projectId: string): string {
  const first = getFirstLeafId(state.stage)
  const id = state.views[first] ? nanoid() : first
  const layout = state.stage
  state.views[id] = { id, projectId, layout }
  for (const leaf of getAllLeafIds(layout)) state.panes[leaf].viewId = id
  state.viewOrder = [...state.viewOrder, id]
  const wasShowing = state.activeViewId === null
  resetStage(state)
  if (wasShowing) {
    state.activeViewId = id
    if (projectId) state.activeViewByProject[projectId] = id
  }
  return id
}

function orderAfter(
  order: readonly string[],
  id: string,
  after: string | null | undefined,
): string[] {
  const next = [...order]
  const afterIndex = after ? next.indexOf(after) : -1
  next.splice(afterIndex === -1 ? next.length : afterIndex + 1, 0, id)
  return next
}

function insertPaneAsView(state: ViewState, pane: PaneGroup, at: ViewInsert): string | undefined {
  if (!pane.chatId) return undefined
  const id = nanoid()
  state.panes[pane.id] = { ...pane, viewId: id }
  state.views[id] = { id, projectId: at.projectId, layout: createLeaf(pane.id) }
  state.viewOrder = orderAfter(state.viewOrder, id, at.after)
  settlePinnedOrder(state)
  return id
}

function insertPaneBeside(
  state: ViewState,
  pane: PaneGroup,
  at: SplitInsert,
): string | null | undefined {
  const home = homeOf(state, at.targetPaneId)
  if (!home) return undefined
  if (pane.chatId && home.kind === BOTTOM) return undefined
  const { direction, placement } = at
  const result = splitLayout(layoutOf(state, home), at.targetPaneId, {
    direction,
    placement,
    leafId: pane.id,
  })
  if (!result) return undefined
  writeLayout(state, home, result.layout)
  const viewId = home.kind === VIEW ? home.viewId : null
  state.panes[pane.id] = { ...pane, viewId }
  if (pane.chatId && home.kind === STAGE) return promoteStage(state, state.activeProjectId ?? '')
  return viewId
}

export function insertPane(
  state: ViewState,
  pane: PaneGroup,
  at: InsertAt,
): string | null | undefined {
  if (state.panes[pane.id]) return undefined
  if (at.kind === VIEW) return insertPaneAsView(state, pane, at)
  return insertPaneBeside(state, pane, at)
}

function transferTabs(state: ViewState, closing: PaneGroup, survivorId: string): void {
  if (closing.editorTabIds.length === 0) return
  const survivor = state.panes[survivorId]
  if (!survivor) return
  const existing = new Set(survivor.editorTabIds)
  for (const tabId of closing.editorTabIds) {
    if (existing.has(tabId)) continue
    survivor.editorTabIds.push(tabId)
    existing.add(tabId)
  }
  if (survivor.editorTabIds.length > 0) survivor.editorOpen = true
  const activeTab = closing.activeEditorTabId
  const survivorHoldsActiveTab = !!activeTab && survivor.editorTabIds.includes(activeTab)
  if (state.activePaneId === closing.id && survivorHoldsActiveTab) {
    survivor.activeEditorTabId = activeTab
  }
}

export function keepUnsavedTabs(
  state: ViewState & { buffers: PaneContent[] },
  paneId: string,
): void {
  const pane = state.panes[paneId]
  if (!pane?.viewId || pane.editorTabIds.length === 0) return
  if (!Array.isArray(state.buffers)) return
  const view = state.views[pane.viewId]
  if (!view || getAllLeafIds(view.layout).length > 1) return
  const kept = pane.editorTabIds.filter((id) =>
    state.buffers.some((b) => b.id === id && hasUnsavedEdits(b)),
  )
  if (kept.length === 0) return
  const stage = state.panes[getFirstLeafId(state.stage)]
  stage.editorTabIds = [...new Set([...stage.editorTabIds, ...kept])]
  stage.activeEditorTabId ??= kept[0]
  stage.editorOpen = true
}

function settleHome(
  state: ViewState,
  pane: PaneGroup,
  home: PaneHome,
  rest: LayoutNode | null,
): void {
  if (home.kind === VIEW) {
    settleView(state, pane, home.viewId, rest)
    return
  }
  if (rest) return
  if (home.kind === STAGE) {
    resetStage(state)
    return
  }
  resetBottom(state)
}

function settleView(
  state: ViewState,
  pane: PaneGroup,
  viewId: string,
  rest: LayoutNode | null,
): void {
  if (!rest) {
    dropRecord(state, viewId, new Set([paneChatWorkspaceId(pane)]))
    return
  }
  if (!viewHasChat(state, viewId)) removeView(state, viewId)
}

function closeInHome(state: ViewState, pane: PaneGroup, home: PaneHome): LayoutNode | null {
  const rest = closeLayout(layoutOf(state, home), pane.id)
  if (!rest) return null
  const next = normalizeLayout(rest)
  writeLayout(state, home, next)
  const survivor = getFirstLeafId(next)
  transferTabs(state, pane, survivor)
  if (state.activePaneId === pane.id) state.activePaneId = survivor
  return rest
}

export function removePane(state: ViewState, paneId: string): void {
  const pane = state.panes[paneId]
  if (!pane) return
  const home = homeOf(state, paneId)
  const rest = home ? closeInHome(state, pane, home) : null
  delete state.panes[paneId]
  forgetPaneId(state, paneId)
  if (home) settleHome(state, pane, home, rest)
}

function moveToNewView(state: ViewState, pane: PaneGroup, from: PaneHome, at: ViewInsert): boolean {
  if (!pane.chatId) return false
  const rest = closeLayout(layoutOf(state, from), pane.id)
  if (!rest) return false
  writeLayout(state, from, normalizeLayout(rest))
  const id = nanoid()
  pane.viewId = id
  state.views[id] = { id, projectId: at.projectId, layout: createLeaf(pane.id) }
  state.viewOrder = orderAfter(state.viewOrder, id, at.after)
  if (from.kind === VIEW && !viewHasChat(state, from.viewId)) removeView(state, from.viewId)
  return true
}

function isSameTree(from: PaneHome, to: PaneHome): boolean {
  if (from.kind !== to.kind) return false
  return from.kind !== VIEW || (to.kind === VIEW && from.viewId === to.viewId)
}

function splitRequest(at: SplitInsert, leafId: string) {
  return { direction: at.direction, placement: at.placement, leafId }
}

function moveWithinTree(
  state: ViewState,
  pane: PaneGroup,
  home: PaneHome,
  at: SplitInsert,
): boolean {
  const rest = closeLayout(layoutOf(state, home), pane.id)
  if (!rest) return false
  const result = splitLayout(normalizeLayout(rest), at.targetPaneId, splitRequest(at, pane.id))
  if (!result) return false
  writeLayout(state, home, result.layout)
  return true
}

function moveAcrossTrees(
  state: ViewState,
  pane: PaneGroup,
  homes: { from: PaneHome; to: PaneHome },
  at: SplitInsert,
): boolean {
  const { from, to } = homes
  const result = splitLayout(layoutOf(state, to), at.targetPaneId, splitRequest(at, pane.id))
  if (!result) return false
  writeLayout(state, to, result.layout)
  const rest = closeLayout(layoutOf(state, from), pane.id)
  if (rest) writeLayout(state, from, normalizeLayout(rest))
  pane.viewId = to.kind === VIEW ? to.viewId : null
  settleHome(state, pane, from, rest)
  if (pane.chatId && to.kind === STAGE) promoteStage(state, state.activeProjectId ?? '')
  return true
}

function moveBeside(state: ViewState, pane: PaneGroup, from: PaneHome, at: SplitInsert): boolean {
  if (pane.id === at.targetPaneId) return false
  const to = homeOf(state, at.targetPaneId)
  if (!to) return false
  if (pane.chatId && to.kind === BOTTOM) return false
  if (isSameTree(from, to)) return moveWithinTree(state, pane, from, at)
  return moveAcrossTrees(state, pane, { from, to }, at)
}

export function movePane(state: ViewState, paneId: string, at: InsertAt): boolean {
  const pane = state.panes[paneId]
  const from = homeOf(state, paneId)
  if (!pane || !from) return false
  if (at.kind === VIEW) return moveToNewView(state, pane, from, at)
  return moveBeside(state, pane, from, at)
}

export function fillPane(state: ViewState, paneId: string, chat: ChatSeat): string | undefined {
  const pane = state.panes[paneId]
  const home = homeOf(state, paneId)
  const unfillable = !pane || !home || home.kind === BOTTOM
  if (unfillable || pane.chatId) return undefined
  pane.chatId = chat.chatId
  pane.runnerId = chat.runnerId
  pane.workspaceId = chat.workspaceId ?? null
  if (home.kind === STAGE) return promoteStage(state, chat.projectId)
  return home.viewId
}
