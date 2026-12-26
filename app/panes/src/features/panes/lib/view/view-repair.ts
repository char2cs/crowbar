import { nanoid } from 'nanoid'
import { BOTTOM_PANE_ID, ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import type { LayoutNode } from '@/features/panes/types/layout/layout-node'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import type { ViewRecord } from '@/features/panes/types/view/view-record'
import type { ViewState } from '@/features/panes/types/view/view-state'
import type { WorkspaceLayout } from '@/features/panes/types/layout/workspace-layout'
import { createLeaf, getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { settlePinnedOrder } from './view-pins'
import { makePane, settleFocus } from './view-state'

interface Claims {
  source: Record<string, PaneGroup>
  panes: Record<string, PaneGroup>
  chatsSeen: Set<string>
}

function pruneLayout(node: LayoutNode, keep: (paneId: string) => boolean): LayoutNode | null {
  if (!node || typeof node !== 'object') return null
  if (node.type === 'pane') return typeof node.id === 'string' && keep(node.id) ? node : null
  const isCompleteSplit = node.type === 'split' && node.first && node.second
  if (!isCompleteSplit) return null
  const first = pruneLayout(node.first, keep)
  const second = pruneLayout(node.second, keep)
  if (!first) return second
  if (!second) return first
  return first === node.first && second === node.second ? node : { ...node, first, second }
}

function claim(claims: Claims, paneId: string, viewId: string | null): boolean {
  const { source, panes, chatsSeen } = claims
  const pane = source[paneId]
  if (!pane || panes[paneId]) return false
  if ((pane.viewId ?? null) !== viewId) return false
  if (viewId === null && pane.chatId) return false
  if (pane.chatId) {
    if (chatsSeen.has(pane.chatId)) return false
    chatsSeen.add(pane.chatId)
  }
  panes[paneId] = { ...pane, id: paneId, viewId }
  return true
}

function discardLeaves(claims: Claims, leaves: readonly string[]): void {
  for (const paneId of leaves) {
    const chatId = claims.panes[paneId].chatId
    if (chatId) claims.chatsSeen.delete(chatId)
    delete claims.panes[paneId]
  }
}

function repairViews(
  input: Partial<ViewState>,
  claims: Claims,
): { views: Record<string, ViewRecord>; viewOrder: string[] } {
  const inputViews = input.views ?? {}
  const orderIds = [...new Set([...(input.viewOrder ?? []), ...Object.keys(inputViews)])].filter(
    (id) => inputViews[id],
  )
  const views: Record<string, ViewRecord> = {}
  const viewOrder: string[] = []
  for (const id of orderIds) {
    const view = inputViews[id]
    const layout = pruneLayout(view.layout, (paneId) => claim(claims, paneId, id))
    const leaves = layout ? getAllLeafIds(layout) : []
    if (!layout || !leaves.some((paneId) => claims.panes[paneId].chatId)) {
      discardLeaves(claims, leaves)
      continue
    }
    views[id] = { ...view, id, layout }
    viewOrder.push(id)
  }
  return { views, viewOrder }
}

function freshLeaf(
  claims: Claims,
  views: Record<string, ViewRecord>,
  preferred: string,
): LayoutNode {
  const id = claims.panes[preferred] || views[preferred] ? nanoid() : preferred
  claims.panes[id] = makePane(id, null)
  return createLeaf(id)
}

function repairRootLayout(
  layout: LayoutNode | undefined,
  claims: Claims,
  freshness: { views: Record<string, ViewRecord>; preferred: string },
): LayoutNode {
  const pruned = layout ? pruneLayout(layout, (paneId) => claim(claims, paneId, null)) : null
  return pruned ?? freshLeaf(claims, freshness.views, freshness.preferred)
}

function repairActiveViewByProject(
  input: Partial<ViewState>,
  views: Record<string, ViewRecord>,
): Record<string, string> {
  const entries = Object.entries(input.activeViewByProject ?? {})
  return Object.fromEntries(entries.filter(([projectId, id]) => views[id]?.projectId === projectId))
}

function repairViewState(input: Partial<ViewState>): ViewState {
  const claims: Claims = { source: input.panes ?? {}, panes: {}, chatsSeen: new Set() }
  const { views, viewOrder } = repairViews(input, claims)
  const stage = repairRootLayout(input.stage, claims, { views, preferred: ROOT_PANE_ID })
  const bottomLayout = repairRootLayout(input.bottomLayout, claims, {
    views,
    preferred: BOTTOM_PANE_ID,
  })
  const panes = claims.panes
  const activeViewId = input.activeViewId && views[input.activeViewId] ? input.activeViewId : null
  const fullscreenId = input.fullscreenPaneId
  const repaired: ViewState = {
    panes,
    views,
    viewOrder,
    activeViewId,
    activeViewByProject: repairActiveViewByProject(input, views),
    activeProjectId: input.activeProjectId ?? null,
    stage,
    bottomLayout,
    activePaneId: input.activePaneId ?? '',
    mostRecentActivePaneIds: [...new Set(input.mostRecentActivePaneIds ?? [])].filter(
      (id) => panes[id],
    ),
    fullscreenPaneId: fullscreenId && panes[fullscreenId] ? fullscreenId : null,
  }
  settlePinnedOrder(repaired)
  settleFocus(repaired)
  return repaired
}

export function restoreWindowPaneState(layout: WorkspaceLayout): ViewState {
  const views = layout.views ?? {}
  return repairViewState({
    panes: layout.panes ?? {},
    views,
    viewOrder: layout.viewOrder ?? Object.keys(views),
    activeViewId: layout.activeViewId ?? null,
    activeViewByProject: layout.activeViewByProject ?? {},
    activeProjectId: null,
    stage: layout.stage,
    bottomLayout: layout.bottomLayout,
    activePaneId: layout.activePaneId,
    mostRecentActivePaneIds: layout.mostRecentActivePaneIds ?? [],
    fullscreenPaneId: null,
  })
}
