import { nanoid } from 'nanoid'
import {
  findSplit,
  getAllLeafIds,
  distributeSplit,
  updateSplitSizes,
  getAdjacentLeafId,
} from '@/features/panes/lib/layout/pane-layout'
import { insertPane } from '@/features/panes/lib/view/view-ops'
import { focusPane, makePane, showingLayout, touchPane } from '@/features/panes/lib/view/view-state'
import type { LayoutNode } from '@/features/panes/types/layout/layout-node'
import type { PaneActions } from '@/features/panes/types/pane/pane-actions'
import type { PaneGet } from '@/features/panes/types/pane/pane-get'
import type { PaneSet } from '@/features/panes/types/pane/pane-set'
import type { SplitDirection } from '@/features/panes/types/drop/split-direction'
import type { SplitPlacement } from '@/features/panes/types/drop/split-placement'
import type { ViewState } from '@/features/panes/types/view/view-state'

type NavigationDirection = Parameters<PaneActions['navigateToPane']>[0]

type LayoutActions = Pick<
  PaneActions,
  | 'splitPane'
  | 'setActivePane'
  | 'resizePaneSplit'
  | 'distributePaneSplit'
  | 'togglePaneFullscreen'
  | 'exitPaneFullscreen'
  | 'getAllPaneGroups'
  | 'getPaneById'
  | 'getPaneByEditorTabId'
  | 'getActivePane'
  | 'navigateToPane'
>

interface SplitPaneRequest {
  paneId: string
  direction: SplitDirection
  bufferId: string | undefined
  placement: SplitPlacement
}

function insertSplitPane(state: ViewState, request: SplitPaneRequest): string | null {
  const { paneId, direction, bufferId, placement } = request
  const id = nanoid()
  const pane = makePane(id, null, {
    editorTabIds: bufferId ? [bufferId] : [],
    activeEditorTabId: bufferId ?? null,
    editorOpen: Boolean(bufferId),
    chatSelected: !bufferId,
  })
  const at = { kind: 'split', targetPaneId: paneId, direction, placement } as const
  if (insertPane(state, pane, at) === undefined) return null
  const isShowing = getAllLeafIds(showingLayout(state)).includes(id)
  const onScreen = isShowing || getAllLeafIds(state.bottomLayout).includes(id)
  if (onScreen) state.activePaneId = id
  touchPane(state, id)
  return id
}

function splitPane(set: PaneSet, request: SplitPaneRequest): string | null {
  let newPaneId: string | null = null
  set((state) => {
    newPaneId = insertSplitPane(state, request)
  })
  return newPaneId
}

function rewriteSplitLayout(
  state: ViewState,
  splitId: string,
  rewrite: (layout: LayoutNode) => LayoutNode,
): void {
  if (findSplit(state.stage, splitId)) {
    state.stage = rewrite(state.stage)
    return
  }
  if (findSplit(state.bottomLayout, splitId)) {
    state.bottomLayout = rewrite(state.bottomLayout)
    return
  }
  const view = Object.values(state.views).find((v) => findSplit(v.layout, splitId))
  if (view) view.layout = rewrite(view.layout)
}

function adjacentPaneId(state: ViewState, direction: NavigationDirection): string | null {
  for (const layout of [showingLayout(state), state.bottomLayout]) {
    const adj = getAdjacentLeafId(layout, state.activePaneId, direction)
    if (adj && state.panes[adj]) return adj
  }
  return null
}

function toggleFullscreen(state: ViewState, paneId: string): void {
  state.fullscreenPaneId = state.fullscreenPaneId === paneId ? null : paneId
}

function exitFullscreen(state: ViewState): void {
  state.fullscreenPaneId = null
}

function navigateToPane(set: PaneSet, get: PaneGet, direction: NavigationDirection): void {
  const adj = adjacentPaneId(get(), direction)
  if (!adj) return
  set((state) => {
    state.activePaneId = adj
    touchPane(state, adj)
  })
}

export function createLayoutActions(set: PaneSet, get: PaneGet): LayoutActions {
  return {
    splitPane: (paneId, direction, bufferId, placement = 'after') =>
      splitPane(set, { paneId, direction, bufferId, placement }),
    setActivePane: (paneId) => set((state) => focusPane(state, paneId)),
    resizePaneSplit: (splitId, sizes) =>
      set((state) =>
        rewriteSplitLayout(state, splitId, (layout) => updateSplitSizes(layout, splitId, sizes)),
      ),
    distributePaneSplit: (splitId) =>
      set((state) =>
        rewriteSplitLayout(state, splitId, (layout) => distributeSplit(layout, splitId)),
      ),
    togglePaneFullscreen: (paneId) => set((state) => toggleFullscreen(state, paneId)),
    exitPaneFullscreen: () => set(exitFullscreen),
    getAllPaneGroups: () => Object.values(get().panes),
    getPaneById: (paneId) => get().panes[paneId] ?? null,
    getPaneByEditorTabId: (tabId) =>
      Object.values(get().panes).find((p) => p.editorTabIds.includes(tabId)) ?? null,
    getActivePane: () => get().panes[get().activePaneId] ?? null,
    navigateToPane: (direction) => navigateToPane(set, get, direction),
  }
}
