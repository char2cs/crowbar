import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { SplitDirection } from '../../types/drop/split-direction'
import type { SplitPlacement } from '../../types/drop/split-placement'
export function createPaneBeside(
  paneId: string,
  direction: SplitDirection,
  placement: SplitPlacement = 'after',
  bufferId?: string,
): string | null {
  return (
    windowPaneStore.getState().paneActions.splitPane(paneId, direction, bufferId, placement) ?? null
  )
}
