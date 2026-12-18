import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import type { ViewState } from '../../types/view/view-state'
import { showingLayout } from './view-state'

interface Placement {
  paneId: string
  where: string
  viewId: string | null
}

function present(messages: (string | null)[]): string[] {
  return messages.filter((message): message is string => message !== null)
}

function placementViolations(
  state: ViewState,
  placed: Map<string, string>,
  at: Placement,
): string[] {
  const { paneId, where, viewId } = at
  const pane = state.panes[paneId]
  if (!pane) return [`${where}: leaf ${paneId} names no pane`]
  const prior = placed.get(paneId)
  placed.set(paneId, where)
  return present([
    prior ? `pane ${paneId} is in both ${prior} and ${where}` : null,
    pane.viewId !== viewId ? `pane ${paneId} in ${where} carries viewId ${pane.viewId}` : null,
    viewId === null && pane.chatId ? `${where} pane ${paneId} holds chat ${pane.chatId}` : null,
  ])
}

function viewLayoutViolations(state: ViewState, placed: Map<string, string>): string[] {
  return Object.entries(state.views).flatMap(([key, view]) => {
    const leaves = getAllLeafIds(view.layout)
    const holdsChat = leaves.some((id) => state.panes[id]?.chatId)
    return [
      ...present([view.id !== key ? `view ${key} records id ${view.id}` : null]),
      ...leaves.flatMap((id) =>
        placementViolations(state, placed, { paneId: id, where: `view ${key}`, viewId: key }),
      ),
      ...present([holdsChat ? null : `view ${key} holds no chat`]),
    ]
  })
}

function placedPaneViolations(state: ViewState): string[] {
  const placed = new Map<string, string>()
  const placeAll = (layout: ViewState['stage'], where: string) =>
    getAllLeafIds(layout).flatMap((id) =>
      placementViolations(state, placed, { paneId: id, where, viewId: null }),
    )
  const violations = [
    ...viewLayoutViolations(state, placed),
    ...placeAll(state.stage, 'stage'),
    ...placeAll(state.bottomLayout, 'bottom'),
  ]
  const orphans = Object.keys(state.panes).filter((id) => !placed.has(id))
  return [...violations, ...orphans.map((id) => `pane ${id} is in no layout`)]
}

function chatUniquenessViolations(state: ViewState): string[] {
  const chatPane = new Map<string, string>()
  return Object.values(state.panes).flatMap((pane) => {
    if (!pane.chatId) return []
    const other = chatPane.get(pane.chatId)
    chatPane.set(pane.chatId, pane.id)
    return other ? [`chat ${pane.chatId} is in panes ${other} and ${pane.id}`] : []
  })
}

function viewOrderViolations(state: ViewState): string[] {
  const order = new Set(state.viewOrder)
  const firstUnpinned = state.viewOrder.findIndex((id) => !state.views[id]?.pinned)
  const pinnedAfterUnpinned =
    firstUnpinned >= 0 && state.viewOrder.slice(firstUnpinned).some((id) => state.views[id]?.pinned)
  return [
    ...present([order.size !== state.viewOrder.length ? 'viewOrder has duplicates' : null]),
    ...state.viewOrder.flatMap((id) =>
      state.views[id] ? [] : [`viewOrder names missing view ${id}`],
    ),
    ...Object.keys(state.views).flatMap((id) =>
      order.has(id) ? [] : [`view ${id} missing from viewOrder`],
    ),
    ...present([pinnedAfterUnpinned ? 'a pinned view follows an unpinned one in viewOrder' : null]),
  ]
}

function activeViolations(state: ViewState): string[] {
  const reachable = new Set([
    ...getAllLeafIds(showingLayout(state)),
    ...getAllLeafIds(state.bottomLayout),
  ])
  const { activeViewId, fullscreenPaneId } = state
  const staleProjects = Object.entries(state.activeViewByProject).filter(
    ([projectId, viewId]) => state.views[viewId]?.projectId !== projectId,
  )
  return [
    ...present([
      activeViewId !== null && !state.views[activeViewId]
        ? `activeViewId ${activeViewId} names no view`
        : null,
      reachable.has(state.activePaneId)
        ? null
        : `activePaneId ${state.activePaneId} is not on screen`,
    ]),
    ...staleProjects.map(
      ([projectId, viewId]) => `activeViewByProject[${projectId}] names ${viewId}`,
    ),
    ...present([
      fullscreenPaneId !== null && !state.panes[fullscreenPaneId]
        ? `fullscreenPaneId ${fullscreenPaneId} names no pane`
        : null,
    ]),
  ]
}

export function viewIntegrityViolations(state: ViewState): string[] {
  return [
    ...placedPaneViolations(state),
    ...chatUniquenessViolations(state),
    ...viewOrderViolations(state),
    ...activeViolations(state),
  ]
}
