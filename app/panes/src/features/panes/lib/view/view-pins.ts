import type { ViewState } from '../../types/view/view-state'

type Order = Pick<ViewState, 'views' | 'viewOrder'>

export function settlePinnedOrder(state: Order): void {
  const pinned = state.viewOrder.filter((id) => state.views[id]?.pinned)
  const rest = state.viewOrder.filter((id) => !state.views[id]?.pinned)
  const next = [...pinned, ...rest]
  if (next.some((id, i) => id !== state.viewOrder[i])) state.viewOrder = next
}

function moveBehindPinned(state: Order, viewId: string): void {
  const rest = state.viewOrder.filter((id) => id !== viewId)
  const at = rest.filter((id) => state.views[id]?.pinned).length
  rest.splice(at, 0, viewId)
  state.viewOrder = rest
}

export function pinView(state: Order, viewId: string): void {
  const view = state.views[viewId]
  if (!view || view.pinned) return
  view.pinned = true
  moveBehindPinned(state, viewId)
}

export function unpinView(state: Order, viewId: string): void {
  const view = state.views[viewId]
  if (!view || !view.pinned) return
  delete view.pinned
  moveBehindPinned(state, viewId)
}
