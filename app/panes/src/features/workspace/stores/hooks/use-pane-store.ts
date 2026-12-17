import { useStore } from 'zustand'
import { getAllLeafIds } from '@/features/panes/lib/pane-layout'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import type { PaneActions } from '@/features/panes/types/pane-actions'
import type { PaneGroup } from '@/features/panes/types/pane-group'
import type { LayoutNode } from '@/features/panes/types/layout-node'
import type { ViewRecord } from '@/features/panes/types/view-record'
import { showingLayout } from '@/features/panes/lib/view-state'
function usePaneStore<T>(selector: (state: WindowPaneState) => T): T {
  return useStore(windowPaneStore, selector)
}

export const useViews = (): Record<string, ViewRecord> => usePaneStore((s) => s.views)

export const useStageLayout = (): LayoutNode => usePaneStore((s) => s.stage)

export const useActiveViewId = (): string | null => usePaneStore((s) => s.activeViewId)

export const useFullscreenPaneId = (): string | null => usePaneStore((s) => s.fullscreenPaneId)

export const useActivePaneId = (): string => usePaneStore((s) => s.activePaneId)

export const useIsActivePane = (paneId: string): boolean =>
  usePaneStore((s) => s.activePaneId === paneId)

export const usePaneActions = (): PaneActions => usePaneStore((s) => s.paneActions)

export const usePaneById = (paneId: string): PaneGroup | null =>
  usePaneStore((s) => s.panes[paneId] ?? null)

export const useVisiblePaneCount = (): number => {
  const rootLeaves = usePaneStore((s) => getAllLeafIds(showingLayout(s)).length)
  const bottomLeaves = usePaneStore((s) => getAllLeafIds(s.bottomLayout).length)
  const fullscreenPaneId = usePaneStore((s) => s.fullscreenPaneId)
  const isBottomPaneVisible = useUIState((s) => s.isBottomPaneVisible)

  if (fullscreenPaneId) return 1
  return rootLeaves + (isBottomPaneVisible ? bottomLeaves : 0)
}
