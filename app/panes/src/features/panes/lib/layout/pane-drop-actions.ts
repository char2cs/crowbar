import type { PaneDropTarget } from '../../types/drop/pane-drop-target'
import { ensureBufferInPane } from '../buffer/pane-buffer-actions'
import { getPaneSplitDropOptions } from './pane-drop-zones'
import { createPaneBeside } from '../action/pane-split-actions'

function getOrCreatePaneDropTarget(target: PaneDropTarget): string | null {
  const splitOptions = getPaneSplitDropOptions(target.zone)
  if (!splitOptions) return target.paneId

  return createPaneBeside(target.paneId, splitOptions.direction, splitOptions.placement)
}

export function ensureBufferInPaneDropTarget(
  bufferId: string,
  target: PaneDropTarget,
): string | null {
  const targetPaneId = getOrCreatePaneDropTarget(target)
  if (!targetPaneId) return null

  return ensureBufferInPane(targetPaneId, bufferId)
}
